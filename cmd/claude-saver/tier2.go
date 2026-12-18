package main

import (
"fmt"
"regexp"
"strings"
)

var (
// Leading log timestamps: ISO-8601, syslog, or HH:MM:SS.mmm
leadingTSRe = regexp.MustCompile(`^\s*\[?\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:[.,]\d+)?(?:Z|[+-]\d{2}:?\d{2})?\]?\s*|^\s*\d{2}:\d{2}:\d{2}(?:[.,]\d+)?\s+`)
// Progress bars / spinner lines (ASCII, block glyphs, or trailing percentages)
progressBarRe = regexp.MustCompile(`(?i)^\s*(?:[\[\(]?[#=<>.\-█▓▒░─━═]{4,}[\]\)]?\s*\d{1,3}%|.*(?:downloading|uploading|installing|progress|ETA)\s+.*(?:\d{1,3}%|\[[#=░█-]+\]).*)$`)
// Common stack frame lines (JS/Node, Python, Go, JVM)
stackFrameRe = regexp.MustCompile(`^\s*(?:at\s+.+\(.+:\d+:\d+\)|File\s+".+",\s+line\s+\d+|.+\.go:\d+(?:\s+\+0x[0-9a-f]+)?|Caused by:|Traceback\s+\(most recent call last\):)`)
)

// CompressTier2 applies progress-bar trimming, near-duplicate timestamp collapsing,
// and stack-trace folding while preserving errors and key context.
func CompressTier2(input string) string {
normalized := strings.ReplaceAll(input, "\r\n", "\n")
rawLines := strings.Split(normalized, "\n")

// Pass 1: Progress-bar trimming (also collapse \r overwrite bursts)
trimmed := make([]string, 0, len(rawLines))
progressSkipped := 0
for _, line := range rawLines {
if strings.Contains(input, "\r") && !strings.Contains(line, "\n") {
// Handle carriage-return progress overwrites if caller passed raw \r chunks
parts := strings.Split(line, "\r")
line = parts[len(parts)-1]
}
clean := strings.TrimSpace(line)
if clean == "" {
trimmed = append(trimmed, "")
continue
}
if progressBarRe.MatchString(clean) {
progressSkipped++
continue
}
trimmed = append(trimmed, line)
}

// Pass 2: Near-duplicate timestamp collapsing
collapsed := make([]string, 0, len(trimmed))
var lastKey string
var lastLine string
dupCount := 0

flushDup := func() {
if dupCount > 1 {
collapsed = append(collapsed, fmt.Sprintf("%s  (×%d similar)", lastLine, dupCount))
} else if dupCount == 1 {
collapsed = append(collapsed, lastLine)
}
dupCount = 0
lastKey = ""
lastLine = ""
}

for _, line := range trimmed {
key := normalizeForDedup(line)
if key == "" {
flushDup()
collapsed = append(collapsed, line)
continue
}
if key == lastKey {
dupCount++
continue
}
flushDup()
lastKey = key
lastLine = strings.TrimSpace(line)
dupCount = 1
}
flushDup()

// Pass 3: Stack-trace folding (keep head + tail frames, fold middle noise)
folded := foldStackTraces(collapsed, 4, 2)

var notes []string
if progressSkipped > 0 {
notes = append(notes, fmt.Sprintf("%d progress lines trimmed", progressSkipped))
}
out := strings.Join(folded, "\n")
if len(notes) > 0 {
out = fmt.Sprintf("[claude-saver tier2: %s]\n%s", strings.Join(notes, ", "), out)
}
return out
}

func normalizeForDedup(line string) string {
s := leadingTSRe.ReplaceAllString(line, "")
s = strings.TrimSpace(s)
return s
}

func foldStackTraces(lines []string, keepHead, keepTail int) []string {
out := make([]string, 0, len(lines))
i := 0
for i < len(lines) {
if !stackFrameRe.MatchString(lines[i]) {
out = append(out, lines[i])
i++
continue
}

start := i
for i < len(lines) && (stackFrameRe.MatchString(lines[i]) || strings.HasPrefix(strings.TrimSpace(lines[i]), "...")) {
i++
}
run := lines[start:i]
if len(run) <= keepHead+keepTail+1 {
out = append(out, run...)
continue
}

out = append(out, run[:keepHead]...)
foldedCount := len(run) - keepHead - keepTail
out = append(out, fmt.Sprintf("    ... [%d stack frames folded] ...", foldedCount))
out = append(out, run[len(run)-keepTail:]...)
}
return out
}
