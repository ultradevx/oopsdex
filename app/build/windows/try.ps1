# Installs, updates and removes Oopsdex on a computer that nobody needs, like the ones of GitHub, and compares the
# registry and the folders before and after that. It clicks through the real windows, and saves a picture of each one.
# Usage, in the folder app: pwsh build/windows/try.ps1 <folder for the pictures>
param([Parameter(Mandatory)][string]$Pictures)
$ErrorActionPreference = "Stop"
$PSNativeCommandUseErrorActionPreference = $false # reg gives 1 if it finds nothing

# dist has two of them: one for Intel and AMD, and one for an ARM chip.
$arm = [Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq "Arm64"
$setup = (Get-Item dist\*-setup.exe | Where-Object { ($_.Name -match "-arm64-") -eq $arm }).FullName
$folder = "$env:LOCALAPPDATA\Programs\Oopsdex"
$data = "$env:LOCALAPPDATA\oopsdex"
$settings = "$env:APPDATA\oopsdex"
$start = "$env:APPDATA\Microsoft\Windows\Start Menu\Programs"
$desktop = [Environment]::GetFolderPath("Desktop")
$run = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Run"
$work = Join-Path ([IO.Path]::GetTempPath()) "try-setup"
$terminal = Join-Path $work "terminal.exe"
New-Item -ItemType Directory -Force $Pictures, $work | Out-Null

Add-Type -AssemblyName System.Drawing
Add-Type @'
using System; using System.Collections.Generic; using System.Runtime.InteropServices; using System.Text;
public static class Win {
  delegate bool Each(IntPtr w, IntPtr p);
  [DllImport("user32", CharSet = CharSet.Unicode)] static extern int GetWindowText(IntPtr w, StringBuilder s, int n);
  [DllImport("user32", CharSet = CharSet.Unicode)] static extern IntPtr SendMessage(IntPtr w, int m, IntPtr n, StringBuilder s);
  [DllImport("user32")] static extern bool EnumChildWindows(IntPtr w, Each e, IntPtr p);
  [DllImport("user32")] static extern bool EnumWindows(Each e, IntPtr p);
  [DllImport("user32")] public static extern bool IsWindowVisible(IntPtr w);
  [DllImport("user32")] public static extern bool PostMessage(IntPtr w, int m, IntPtr a, IntPtr b);
  [DllImport("user32")] public static extern bool SetForegroundWindow(IntPtr w);
  [DllImport("user32")] public static extern bool SetProcessDPIAware();
  [DllImport("user32")] public static extern bool PrintWindow(IntPtr w, IntPtr dc, int how);
  [DllImport("user32")] public static extern int GetSystemMetrics(int n);
  [DllImport("dwmapi")] public static extern int DwmGetWindowAttribute(IntPtr w, int what, out Rect r, int size);
  [StructLayout(LayoutKind.Sequential)] public struct Rect { public int L, T, R, B; }
  static List<IntPtr> All(IntPtr of) { var l = new List<IntPtr>(); Each e = (w, p) => { if (IsWindowVisible(w)) l.Add(w); return true; }; if (of == IntPtr.Zero) EnumWindows(e, of); else EnumChildWindows(of, e, IntPtr.Zero); return l; }
  public static string Text(IntPtr w) { var s = new StringBuilder(2000); SendMessage(w, 0x0D, (IntPtr)2000, s); return s.ToString(); }
  public static IntPtr Window(string title) { foreach (var w in All(IntPtr.Zero)) { var s = new StringBuilder(500); GetWindowText(w, s, 500); if (s.ToString().Trim() == title) return w; } return IntPtr.Zero; }
  public static List<string> Texts() { // what somebody can read in the windows
    var l = new List<string>();
    foreach (var w in All(IntPtr.Zero)) {
      var s = new StringBuilder(500); GetWindowText(w, s, 500); var t = s.ToString();
      if (!t.Contains("Oopsdex")) continue;
      l.Add("window: " + t); foreach (var c in All(w)) if (Text(c) != "") l.Add("    " + Text(c));
    }
    return l;
  }
  [DllImport("user32")] static extern bool GetWindowRect(IntPtr w, out Rect r);
  [DllImport("user32")] static extern IntPtr GetParent(IntPtr w);
  public static List<string> Wrong(IntPtr of) { // the parts that are outside of the window, or on top of each other
    var l = new List<string>(); var parts = All(of); Rect a, b;
    foreach (var w in parts) {
      if (Text(w) == "") continue;
      GetWindowRect(GetParent(w), out b); GetWindowRect(w, out a);
      if (a.L < b.L || a.T < b.T || a.R > b.R || a.B > b.B) l.Add("outside: " + Text(w));
      foreach (var x in parts) {
        if (x == w || Text(x) == "" || GetParent(x) != GetParent(w)) continue;
        GetWindowRect(x, out b);
        if (a.L < b.R && b.L < a.R && a.T < b.B && b.T < a.B) l.Add("on top of each other: " + Text(w) + " / " + Text(x));
      }
    }
    return l;
  }
  public static IntPtr Part(IntPtr of, string text) { foreach (var w in All(of)) if (Text(w).Replace("&", "").StartsWith(text)) return w; return IntPtr.Zero; }
}
'@
[Win]::SetProcessDPIAware() | Out-Null

# check goes on after a mistake, so that one run shows all of them. The last lines fail then.
$failed = @()
function check($what, $ok) {
  if ($ok) { Write-Host "ok: $what"; return }
  Write-Host "It fails: $what"
  $script:failed += $what
}

# part is one part of the test. If something never comes, it shows what is there, and the next part starts from nothing.
function part($name, $does) {
  Write-Host "`n---- $name ----"
  try { & $does } catch {
    Write-Host "It stops here: $_ $($_.ScriptStackTrace)"
    $script:failed += "$name ($_)"
    [Win]::Texts() | ForEach-Object { Write-Host "  $_" }
    Get-Process Oopsdex, Un, Un_*, Au_, *-setup, 100, 150, 200 -ErrorAction SilentlyContinue | ForEach-Object { Write-Host "  it runs: $($_.Path)" }
    screen ($name -replace "[^\w]+", "-")
    Get-Process Un, Un_*, Au_, *-setup, 100, 150, 200 -ErrorAction SilentlyContinue | Stop-Process -Force
    if (Test-Path "$folder\Uninstall.exe") { Start-Process "$folder\Uninstall.exe" -ArgumentList "/S", "_?=$folder" -Wait }
    foreach ($place in $folder, $data, $settings) { Remove-Item -Recurse -Force $place -ErrorAction SilentlyContinue }
  }
}

function screen($name) {
  $b = New-Object Drawing.Bitmap ([Win]::GetSystemMetrics(0)), ([Win]::GetSystemMetrics(1))
  [Drawing.Graphics]::FromImage($b).CopyFromScreen(0, 0, 0, 0, $b.Size)
  $b.Save((Join-Path $Pictures "it-stopped-$name.png"))
}

function until($what, $seconds, $is) {
  foreach ($n in 1..($seconds * 5)) { $r = & $is; if ($r) { return $r }; Start-Sleep -Milliseconds 200 }
  throw "It takes too long: $what"
}

# page waits for a page of the window with this text, and saves a picture of it.
function page($title, $text, $picture) {
  $w = until "the page '$text'" 60 { $w = [Win]::Window($title); if ($w -ne 0 -and [Win]::Part($w, $text) -ne 0) { $w } }
  Start-Sleep -Milliseconds 500
  $wrong = [Win]::Wrong($w)
  check "everything has its place on the page '$text'" ($wrong.Count -eq 0)
  $wrong | ForEach-Object { Write-Host "  $_" }
  if ($picture) { picture $w $picture }
}

function picture($w, $name) {
  [Win]::SetForegroundWindow($w) | Out-Null
  Start-Sleep -Milliseconds 300
  $r = New-Object Win+Rect
  [Win]::DwmGetWindowAttribute($w, 9, [ref]$r, 16) | Out-Null # without the shadow
  $wide, $high = ($r.R - $r.L), ($r.B - $r.T)
  $b = New-Object Drawing.Bitmap $wide, $high
  $g = [Drawing.Graphics]::FromImage($b)
  if ($r.L -ge 0 -and $r.T -ge 0 -and $r.R -le [Win]::GetSystemMetrics(0) -and $r.B -le [Win]::GetSystemMetrics(1)) {
    $g.CopyFromScreen($r.L, $r.T, 0, 0, $b.Size)
  } else { # it is larger than this screen
    $dc = $g.GetHdc(); [Win]::PrintWindow($w, $dc, 2) | Out-Null; $g.ReleaseHdc($dc)
  }
  $b.Save((Join-Path $Pictures "$name.png")); $g.Dispose(); $b.Dispose()
}

function click($title, $text) {
  $w = [Win]::Window($title)
  $part = [Win]::Part($w, $text)
  check "'$title' has '$text'" ($part -ne 0)
  [Win]::SetForegroundWindow($w) | Out-Null
  [Win]::PostMessage($part, 0xF5, 0, 0) | Out-Null
  Start-Sleep -Milliseconds 300
}

function closed($title) { until "'$title' closes" 30 { [Win]::Window($title) -eq 0 } | Out-Null }

# state is everything that must be the same again at the end. Windows writes its own notes about each program that
# somebody starts. Their places are in $notes. The start with Windows is below Explorer too, so it has its own line.
$notes = "FeatureUsage|MuiCache|AppCompatFlags|UserAssist|\\Explorer\\|ActivityDataModel|BagMRU|TypedPaths|UFH\\SHC|\\Start\\TileProperties"
# Windows updates its own apps at any time, and each of them adds keys right below Software\Classes. So there, only the keys
# count that Oopsdex uses, also if they are empty. A key with the name Oopsdex in it is found by the first list anyway.
$ofOthers = "\\Software\\Classes\\(?!(\*|Directory|CLSID|AppUserModelId|Applications|[^\\]*oopsdex[^\\]*)$)[^\\]+$"
function state {
  $out = @()
  foreach ($line in (reg query HKCU /s /f oopsdex 2> $null)) {
    if ($line -match "^HKEY") { $key = $line }
    if ($line -and $line -notmatch "^End of search" -and $key -notmatch $notes) { $out += "$key | $line" }
  }
  foreach ($place in "Software", "Software\Classes", "Software\Classes\CLSID", "Software\Classes\AppUserModelId", "Software\Classes\``*\shell", "Software\Classes\Directory\shell", "Software\Microsoft\Windows\CurrentVersion\Uninstall") {
    if (Test-Path "HKCU:\$place") { foreach ($k in (Get-ChildItem "HKCU:\$place" -ErrorAction SilentlyContinue)) { if ($k.Name -notmatch $ofOthers) { $out += "key $($k.Name)" } } }
  }
  foreach ($place in "Environment", "Software\Microsoft\Windows\CurrentVersion\Run", "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run") {
    $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey($place)
    if ($key) { foreach ($n in $key.GetValueNames()) { $out += "value $place | $n | $($key.GetValueKind($n)) | $($key.GetValue($n, '', 'DoNotExpandEnvironmentNames'))" } }
  }
  foreach ($place in $env:LOCALAPPDATA, $env:APPDATA) {
    foreach ($f in (Get-ChildItem -Recurse -Force $place -ErrorAction SilentlyContinue)) { if ($f.FullName -match "oopsdex") { $out += $f.FullName } }
    # The Start menu of Windows 11 makes this folder for its own pictures.
    foreach ($f in (Get-ChildItem -Force $place)) { if ($f.Name -ne "PlaceholderTileLogoFolder") { $out += $f.FullName } }
  }
  foreach ($place in $start, $desktop) { foreach ($f in (Get-ChildItem -Recurse -Force $place)) { $out += $f.FullName } }
  # The Firefox of this computer updates itself, and makes these at any time.
  $out | Where-Object { $_ -notmatch "\\Mozilla$" } | Sort-Object -Unique
}

function same($what, $before, $except = "nothing") {
  $diff = Compare-Object $before @(state) | Where-Object InputObject -notlike "$except*"
  $diff | ForEach-Object { Write-Host "  $($_.SideIndicator) $($_.InputObject)" }
  check $what (-not $diff)
}

function keep($name) { # puts a file into the quarantine
  $file = Join-Path $work $name
  Set-Content $file "this is $name"
  & $terminal guard --quarantine $file --yes | Out-Null
  check "$name is in the quarantine" (-not (Test-Path $file))
  $file
}

function kept { @(Get-ChildItem "$data\quarantine\*.kept" -ErrorAction SilentlyContinue).Count }
function starts { (Get-Item $run -ErrorAction SilentlyContinue).Property -contains "Oopsdex" }
function menu { Test-Path "Registry::HKCU\Software\Classes\Directory\shell\Oopsdex\command" }
function silent($program) { # the uninstaller copies itself and goes on, so nobody can wait for its first part
  Start-Process $program -ArgumentList "/S" -Wait
  if ($program -like "*Uninstall.exe") { until "the uninstaller ends" 60 { -not (Get-Process Un, Un_*, Au_ -ErrorAction SilentlyContinue) -and -not (Test-Path $folder) } | Out-Null }
}

$setupTitle, $goneTitle = "Oopsdex Setup", "Uninstall Oopsdex"
if (-not (Test-Path $run)) { New-Item $run | Out-Null }
$before = @(state)

part "Install it with everything, and update it while it is open" {
  Start-Process $setup
  page $setupTitle "Welcome" "install-1"
  click $setupTitle "Next"
  page $setupTitle "What do you want?" "install-2"
  click $setupTitle "Also the program for the terminal"
  click $setupTitle "Install"
  page $setupTitle "Oopsdex is ready" "install-4"
  click $setupTitle "Finish"
  closed $setupTitle
  $app = until "Oopsdex opens" 30 { Get-Process Oopsdex -ErrorAction SilentlyContinue }
  $window = until "its window comes" 30 { $w = [Win]::Window("Oopsdex"); if ($w -ne 0) { $w } }
  Start-Sleep 8
  picture $window "install-5-first-start"
  check "it starts with the computer" (starts)
  check "it is in the right-click menu" (menu)
  check "the menus of files have it too" (Test-Path -LiteralPath "Registry::HKCU\Software\Classes\*\shell\Oopsdex\command")
  check "its icons are there" ((Test-Path "$desktop\Oopsdex.lnk") -and (Test-Path "$start\Oopsdex.lnk") -and (Test-Path "$start\Uninstall Oopsdex.lnk"))
  check "the icons say what it is" ((New-Object -ComObject WScript.Shell).CreateShortcut("$desktop\Oopsdex.lnk").Description -match "Looks for malware")
  # The same list that the Start menu and the search of Windows use.
  check "the search finds it" ([bool](until "Windows knows it" 60 { @(Get-StartApps | Where-Object Name -eq "Oopsdex").Count -eq 1 }))
  check "the window Run finds it" ((Get-Item "HKCU:\Software\Microsoft\Windows\CurrentVersion\App Paths\Oopsdex.exe").GetValue("") -eq "$folder\Oopsdex.exe")
  $entry = Get-ItemProperty "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Oopsdex"
  check "the settings of Windows say who made it, and where help is" ($entry.Publisher -eq "ultradevx" -and $entry.InstallLocation -eq $folder -and $entry.HelpLink -match "github.com" -and $entry.EstimatedSize -gt 1000)
  check "the program for the terminal works" ((& "$folder\bin\oopsdex.exe" --version) -match "\d")
  check "terminals find it" (([Environment]::GetEnvironmentVariable("Path", "User") -split ";") -contains "$folder\bin")
  Copy-Item "$folder\bin\oopsdex.exe" $terminal
  foreach ($program in "$folder\Oopsdex.exe", "$folder\bin\oopsdex.exe") {
    $bytes = [IO.File]::ReadAllBytes($program)
    $chip = [BitConverter]::ToUInt16($bytes, [BitConverter]::ToInt32($bytes, 0x3c) + 4)
    check "$(Split-Path -Leaf $program) is for the chip of this computer" ($chip -eq $(if ($arm) { 0xaa64 } else { 0x8664 }))
  }

  # Check with Oopsdex
  $file = Join-Path $work "a file to check.txt"
  Set-Content $file "hello"
  Start-Process "$folder\Oopsdex.exe" -ArgumentList "--check", "`"$file`""
  until "it is in the history" 60 { (Get-Content "$data\history.jsonl" -ErrorAction SilentlyContinue) -match "a file to check" } | Out-Null
  check "only one Oopsdex runs" (@(Get-Process Oopsdex).Count -eq 1)

  # Update it while it is open
  keep "one.exe" | Out-Null
  keep "two.exe" | Out-Null
  Set-Content "$settings\app.json" '{"asked": true, "told": true, "look": "dark"}'
  Set-Content "$settings\guard.json" "{}"
  $files = "$settings\app.json", "$settings\guard.json", "$data\history.jsonl"
  $was = ($files + (Get-ChildItem "$data\quarantine\*.kept").FullName | Get-FileHash).Hash
  silent $setup
  check "the open one ended" ($app.WaitForExit(1000))
  check "the settings, the history and the quarantine are the same" (-not (Compare-Object $was ($files + (Get-ChildItem "$data\quarantine\*.kept").FullName | Get-FileHash).Hash))
  check "the choices are the same" ((starts) -and (menu) -and (Test-Path "$desktop\Oopsdex.lnk") -and (Test-Path "$folder\bin\oopsdex.exe"))
  check "it isn't in the PATH twice" (@([Environment]::GetEnvironmentVariable("Path", "User") -split ";" -eq "$folder\bin").Count -eq 1)
  Start-Process $setup
  page $setupTitle "Oopsdex is already here" "again-1"
  click $setupTitle "Cancel"
  closed $setupTitle

  # Something broke the program, and somebody repairs it with the installer
  $good = (Get-FileHash "$folder\Oopsdex.exe").Hash
  Set-Content "$folder\Oopsdex.exe" "broken"
  Remove-Item "$start\Oopsdex.lnk"
  Start-Process $setup
  page $setupTitle "Oopsdex is already here"
  click $setupTitle "Next" # "Repair it" is chosen
  page $setupTitle "Oopsdex is repaired" "again-4-repaired"
  click $setupTitle "Open Oopsdex"
  click $setupTitle "Finish"
  closed $setupTitle
  check "the program works again" ((Get-FileHash "$folder\Oopsdex.exe").Hash -eq $good)
  check "it is in the Start menu again" (Test-Path "$start\Oopsdex.lnk")
  check "the settings, the history and the quarantine are the same after the repair" (-not (Compare-Object $was ($files + (Get-ChildItem "$data\quarantine\*.kept").FullName | Get-FileHash).Hash))
  check "the choices are the same after the repair" ((starts) -and (menu) -and (Test-Path "$desktop\Oopsdex.lnk") -and (Test-Path "$folder\bin\oopsdex.exe"))

  # Uninstall opens the uninstaller
  Start-Process $setup
  page $setupTitle "Oopsdex is already here"
  click $setupTitle "Uninstall it"
  click $setupTitle "Next"
  page $goneTitle "Remove Oopsdex?"
  click $goneTitle "Cancel"
  closed $goneTitle
  check "nothing is gone without a yes" ((Test-Path "$folder\Oopsdex.exe") -and (starts))

  # The first versions didn't ask everybody about the icon on the desktop, so "Change what is installed" offers it once. Who said no
  # isn't asked again.
  foreach ($answer in $null, "0") {
    Remove-Item "$desktop\Oopsdex.lnk"
    if ($answer) { Set-ItemProperty "HKCU:\Software\Oopsdex" Icon $answer } else { Remove-ItemProperty "HKCU:\Software\Oopsdex" Icon }
    Start-Process $setup
    page $setupTitle "Oopsdex is already here"
    click $setupTitle "Change what is installed"
    click $setupTitle "Next"
    page $setupTitle "What do you want?"
    click $setupTitle "Change"
    page $setupTitle "Oopsdex is ready"
    click $setupTitle "Open Oopsdex"
    click $setupTitle "Finish"
    closed $setupTitle
    check "the icon is there$(if ($answer) { " only if somebody wants it" })" ((Test-Path "$desktop\Oopsdex.lnk") -eq (-not $answer))
  }
  Set-ItemProperty "HKCU:\Software\Oopsdex" Icon "1"
  Copy-Item "$start\Oopsdex.lnk" "$desktop\Oopsdex.lnk"
}

part "Update it with the button" {
  # The release only knows the server of GitHub, so a test does what the button does, with a server on this computer.
  # Then the installer runs without a window, and opens the new Oopsdex.
  $app = Start-Process "$folder\Oopsdex.exe" -ArgumentList "--window" -PassThru
  until "its window comes" 30 { [Win]::Window("Oopsdex") -ne 0 } | Out-Null
  $env:REAL_FILE, $env:REAL_PLACE, $env:REAL_KIND = $setup, "$folder\Oopsdex.exe", "installer"
  $env:REAL_VERSION = (Get-Item $setup).Name -replace "^Oopsdex-|(-arm64)?-setup.exe$"
  go test -count=1 -run "^TestReal$" -v ./internal/newer | Write-Host
  check "the update starts" ($LASTEXITCODE -eq 0)
  check "the old one ends" ($app.WaitForExit(60000))
  $new = until "the new one opens" 60 { Get-Process Oopsdex -ErrorAction SilentlyContinue | Where-Object { $_.Id -ne $app.Id } }
  until "its window comes" 30 { [Win]::Window("Oopsdex") -ne 0 } | Out-Null
  check "no window of the installer is there" ([Win]::Window($setupTitle) -eq 0)
  check "the choices are the same" ((starts) -and (menu) -and (Test-Path "$desktop\Oopsdex.lnk") -and (Test-Path "$folder\bin\oopsdex.exe"))
  check "the settings are the same" ((Get-Content "$settings\app.json" -Raw) -match '"look": *"dark"')
  Start-Process "$folder\Oopsdex.exe" -ArgumentList "--quit" -Wait
  check "the new one ends" ($new.WaitForExit(10000))
  Remove-Item -Recurse -Force (Join-Path ([IO.Path]::GetTempPath()) "try-update")
}

part "Remove it, but a file can't go back" {
  Set-Content (Join-Path $work "one.exe") "another file"
  $app = Start-Process "$folder\Oopsdex.exe" -PassThru
  until "its window comes" 30 { [Win]::Window("Oopsdex") -ne 0 } | Out-Null
  Start-Sleep 5
  Start-Process "$folder\Uninstall.exe"
  page $goneTitle "Remove Oopsdex?" "uninstall-1"
  click $goneTitle "Next"
  page $goneTitle "2 files are in the quarantine" "uninstall-2"
  click $goneTitle "Bring back"
  click $goneTitle "Uninstall"
  $ask = until "the question comes" 60 { $w = [Win]::Window("Uninstall Oopsdex"); $q = [Win]::Window("Oopsdex Uninstall"); foreach ($x in $q, $w) { if ($x -ne 0 -and [Win]::Part($x, "No") -ne 0) { $x; break } } }
  picture $ask "uninstall-2-a-file-can-not-go-back"
  [Win]::PostMessage([Win]::Part($ask, "No"), 0xF5, 0, 0) | Out-Null
  closed $goneTitle
  check "the open one ended" ($app.WaitForExit(1000))
  check "Oopsdex is still installed" ((Test-Path "$folder\Oopsdex.exe") -and (starts) -and (Test-Path "$settings\app.json"))
  check "one file is back, and one isn't" ((Test-Path (Join-Path $work "two.exe")) -and (kept) -eq 1)
  check "the other file is the same" ((Get-Content (Join-Path $work "one.exe")) -eq "another file")
}

part "Remove everything" {
  Start-Process "$folder\Uninstall.exe"
  page $goneTitle "Remove Oopsdex?"
  click $goneTitle "Next"
  page $goneTitle "1 file is in the quarantine"
  click $goneTitle "Also delete the list"
  click $goneTitle "Uninstall"
  page $goneTitle "Oopsdex is gone" "uninstall-3"
  check "nothing is left, says the page" ([Win]::Part([Win]::Window($goneTitle), "Nothing of it is left") -ne 0)
  click $goneTitle "Finish"
  closed $goneTitle
  same "everything is like before" $before
}

part "Install and remove it without a window" {
  silent $setup
  check "it is installed" ((Test-Path "$folder\Oopsdex.exe") -and (Test-Path "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Oopsdex"))
  check "it adds nothing that nobody chose" (-not (starts) -and -not (menu) -and -not (Test-Path "$desktop\Oopsdex.lnk") -and -not (Test-Path "$folder\bin"))
  foreach ($how in "--hidden", "--window") {
    $app = Start-Process "$folder\Oopsdex.exe" -ArgumentList $how -PassThru
    if ($how -eq "--window") { # somebody clicks again while the window comes. If that stops the app, --quit does nothing
      foreach ($again in 1..4) { Start-Sleep -Milliseconds 400; Start-Process "$folder\Oopsdex.exe" }
    }
    Start-Sleep 15
    check "it still runs after $how" (-not $app.HasExited)
    Start-Process "$folder\Oopsdex.exe" -ArgumentList "--quit" -Wait
    check "it ends after --quit" ($app.WaitForExit(10000))
  }
  keep "three.exe" | Out-Null
  $app = Start-Process "$folder\Oopsdex.exe" -ArgumentList "--hidden" -PassThru
  Start-Sleep 5
  silent "$folder\Uninstall.exe"
  check "the open one ended by itself" ($app.WaitForExit(1000))
  check "the file is still in the quarantine, and a text explains it" ((kept) -eq 1 -and (Get-Content "$data\READ ME.txt" -Raw) -match "1 file is still in its quarantine")
  same "nothing else is left" $before $data
  check "nothing else is in that folder" (-not (Compare-Object @("READ ME.txt", "lock", "quarantine") (Get-ChildItem $data).Name | Where-Object InputObject -ne "lock"))
}

part "Install it again, and bring the file back" {
  silent $setup
  check "the text is gone" (-not (Test-Path "$data\READ ME.txt"))
  Start-Process "$start\Uninstall Oopsdex.lnk"
  page $goneTitle "Remove Oopsdex?"
  click $goneTitle "Next"
  page $goneTitle "1 file is in the quarantine"
  click $goneTitle "Bring back"
  click $goneTitle "Uninstall"
  page $goneTitle "Oopsdex is gone"
  click $goneTitle "Finish"
  closed $goneTitle
  check "the file is back" ((Get-Content (Join-Path $work "three.exe")) -eq "this is three.exe")
  same "everything is like before" $before
}

# rules changes what Windows asks, and blocks a program, like somebody on the pages Rules and Firewall. control is what
# Windows has of that.
$policies = "HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System"
function rules {
  $env:OOPSDEX_REAL, $env:OOPSDEX_KEEP = "$folder\Oopsdex.exe", "$settings\control.json"
  go test -count=1 -run "^TestRealKeep$" -v ./internal/control | Write-Host
  check "the rules are there" ($LASTEXITCODE -eq 0 -and (control) -eq "600, 2 rules")
}
function control { "$((Get-ItemProperty $policies).InactivityTimeoutSecs), $(@(Get-NetFirewallRule -Group Oopsdex -ErrorAction SilentlyContinue).Count) rules" }

part "Take back the rules of Windows" {
  $was = control
  silent $setup
  rules
  Start-Process "$folder\Uninstall.exe"
  page $goneTitle "Remove Oopsdex?"
  click $goneTitle "Next"
  page $goneTitle "Your history and settings"
  click $goneTitle "Next"
  page $goneTitle "2 rules are still in Windows" "uninstall-2-rules"
  click $goneTitle "Uninstall"
  page $goneTitle "Oopsdex is gone"
  check "nothing is left, says the page" ([Win]::Part([Win]::Window($goneTitle), "Nothing of it is left") -ne 0)
  click $goneTitle "Finish"
  closed $goneTitle
  check "Windows is like before" ((control) -eq $was)
  same "everything is like before" $before
}

part "Leave the rules in Windows, and take them back later" {
  $was = control
  silent $setup
  rules
  Start-Process "$folder\Uninstall.exe"
  page $goneTitle "Remove Oopsdex?"
  click $goneTitle "Next"
  page $goneTitle "Your history and settings"
  click $goneTitle "Next"
  page $goneTitle "2 rules are still in Windows"
  click $goneTitle "Leave in Windows"
  click $goneTitle "Uninstall"
  page $goneTitle "Oopsdex is gone" "uninstall-3-rules-stay"
  check "the page says it" ([Win]::Part([Win]::Window($goneTitle), "Your rules are still in Windows") -ne 0)
  click $goneTitle "Finish"
  closed $goneTitle
  check "the rules are still there" ((control) -eq "600, 2 rules")
  check "a text explains it, and what was there before is still known" ((Get-Content "$data\READ ME.txt" -Raw) -match "2 rules of Oopsdex are still in Windows" -and (Test-Path "$settings\control.json"))
  silent $setup
  silent "$folder\Uninstall.exe" # without a window, nobody can answer
  check "the rules are still there, also without a window" ((control) -eq "600, 2 rules" -and (Test-Path "$data\READ ME.txt"))
  silent $setup
  Start-Process "$folder\Uninstall.exe"
  page $goneTitle "Remove Oopsdex?"
  click $goneTitle "Next"
  page $goneTitle "Your history and settings"
  click $goneTitle "Next"
  page $goneTitle "2 rules are still in Windows"
  click $goneTitle "Uninstall"
  page $goneTitle "Oopsdex is gone"
  click $goneTitle "Finish"
  closed $goneTitle
  check "Windows is like before" ((control) -eq $was)
  same "everything is like before" $before
}

part "Each page, also with larger text" {
  foreach ($scale in 100, 150, 200) {
    Start-Process (Get-Item "look\$scale.exe").FullName
    page $setupTitle "Welcome" "install-1-at-$scale"
    click $setupTitle "Next"
    page $setupTitle "What do you want?" "install-2-at-$scale"
    click $setupTitle "Install"
    page $setupTitle "Installing" "install-3-at-$scale"
    page $setupTitle "Oopsdex is ready" "install-4-at-$scale"
    click $setupTitle "Open Oopsdex"
    click $setupTitle "Finish"
    closed $setupTitle
    keep "four.exe" | Out-Null
    Start-Process "$folder\Uninstall.exe"
    page $goneTitle "Remove Oopsdex?" "uninstall-1-at-$scale"
    click $goneTitle "Next"
    page $goneTitle "1 file is in the quarantine" "uninstall-2-at-$scale"
    click $goneTitle "Uninstall"
    page $goneTitle "Removing" "uninstall-2-removing-at-$scale"
    page $goneTitle "Oopsdex is gone" "uninstall-3-at-$scale"
    click $goneTitle "Finish"
    closed $goneTitle
  }
  same "everything is like before" $before
}

if ($failed) { throw "$($failed.Count) of the checks failed: $($failed -join ', ')" }
