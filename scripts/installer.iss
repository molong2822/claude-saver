[Setup]
AppName=Claude Saver
AppVersion=0.1.7
DefaultDirName={localappdata}\ClaudeSaver
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
OutputDir=..\dist
OutputBaseFilename=ClaudeSaver-Setup
Compression=lzma
SolidCompression=yes

[Files]
Source: "..\dist\claude-saver.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{userstartup}\Claude Saver"; Filename: "{app}\claude-saver.exe"; WorkingDir: "{app}"

[Run]
Filename: "{app}\claude-saver.exe"; Description: "Start Claude Saver now"; Flags: nowait postinstall skipifsilent runhidden
Filename: "https://microsoftedge.microsoft.com/addons"; Description: "Open Browser Extension Store"; Flags: shellexec postinstall skipifsilent


