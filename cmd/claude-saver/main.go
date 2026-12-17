package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/http/httputil"
    "net/url"
    "regexp"
    "strings"
    "sync"
)

type Stats struct {
    mu          sync.Mutex
    Requests    int `json:"requests"`
    RawChars    int `json:"raw_chars"`
    CleanChars  int `json:"clean_chars"`
    SavedTokens int `json:"est_saved_tokens"`
}

var (
    stats     Stats
    ansiRe    = regexp.MustCompile( `\x1b\[[0-9;]*[a-zA-Z]` )
    base64Re  = regexp.MustCompile( `[A-Za-z0-9+/=]{200,}` )
    blankRe   = regexp.MustCompile( `\n{3,}` )
)

func compressTier01(input string) string {
    s := ansiRe.ReplaceAllString(input, "")
    s = strings.ReplaceAll(s, "\r\n", "\n")
    s = base64Re.ReplaceAllString(s, "[base64-blob-trimmed]")
    s = blankRe.ReplaceAllString(s, "\n\n")

    lines := strings.Split(s, "\n")
    out := make([]string, 0, len(lines))
    prev := ""
    dupCount := 0

    flushDups := func() {
        if dupCount > 1 {
            out = append(out, fmt.Sprintf("  ... [repeated %d more times]", dupCount-1))
        }
        dupCount = 0
    }

    for _, line := range lines {
        trimmed := strings.TrimSpace(line)
        if trimmed == prev && trimmed != "" {
            dupCount++
            continue
        }
        flushDups()
        prev = trimmed
        out = append(out, line)
    }
    flushDups()

    return strings.TrimSpace(strings.Join(out, "\n"))
}

func recordStats(rawLen, cleanLen int) {
    if cleanLen > rawLen {
        cleanLen = rawLen
    }
    savedChars := rawLen - cleanLen
    estTokens := savedChars / 4

    stats.mu.Lock()
    defer stats.mu.Unlock()
    stats.Requests++
    stats.RawChars += rawLen
    stats.CleanChars += cleanLen
    stats.SavedTokens += estTokens
}

func compressJSONStrings(v any) any {
    switch val := v.(type) {
    case string:
        if len(val) > 120 {
            return compressTier01(val)
        }
        return val
    case []any:
        for i, item := range val {
            val[i] = compressJSONStrings(item)
        }
        return val
    case map[string]any:
        for k, item := range val {
            val[k] = compressJSONStrings(item)
        }
        return val
    default:
        return v
    }
}

func main() {
    target, _ := url.Parse("https://api.anthropic.com")
    proxy := httputil.NewSingleHostReverseProxy(target)

    origDirector := proxy.Director
    proxy.Director = func(req *http.Request) {
        origDirector(req)
        req.Host = target.Host

        if req.Body != nil && strings.Contains(req.Header.Get("Content-Type"), "application/json") {
            bodyBytes, err := io.ReadAll(req.Body)
            if err == nil && len(bodyBytes) > 0 {
                var payload any
                if json.Unmarshal(bodyBytes, &payload) == nil {
                    rawLen := len(bodyBytes)
                    compressed := compressJSONStrings(payload)
                    if newBytes, err := json.Marshal(compressed); err == nil {
                        recordStats(rawLen, len(newBytes))
                        req.Body = io.NopCloser(bytes.NewReader(newBytes))
                        req.ContentLength = int64(len(newBytes))
                        return
                    }
                }
                req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
            }
        }
    }

    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        fmt.Fprintln(w, `{"status":"ok","port":4949}`)
    })

    http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        stats.mu.Lock()
        defer stats.mu.Unlock()
        _ = json.NewEncoder(w).Encode(stats)
    })

    http.HandleFunc("/compress", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }
        if r.Method != http.MethodPost {
            http.Error(w, "POST required", http.StatusMethodNotAllowed)
            return
        }
        var req struct {
            Text string `json:"text"`
        }
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, "invalid json", http.StatusBadRequest)
            return
        }
        cleaned := compressTier01(req.Text)
        recordStats(len(req.Text), len(cleaned))
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(map[string]any{
            "compressed":       cleaned,
            "raw_chars":        len(req.Text),
            "clean_chars":      len(cleaned),
            "est_saved_tokens": (len(req.Text) - len(cleaned)) / 4,
        })
    })

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path == "/" {
            fmt.Fprintln(w, "claude-saver proxy running on http://127.0.0.1:4949")
            return
        }
        proxy.ServeHTTP(w, r)
    })

    fmt.Println("claude-saver listening on http://127.0.0.1:4949")
    if err := http.ListenAndServe("127.0.0.1:4949", nil); err != nil {
        panic(err)
    }
}
