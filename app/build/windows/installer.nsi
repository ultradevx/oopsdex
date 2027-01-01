; The installer for Windows, in four steps, and the uninstaller, in three. Oopsdex is only for the user who
; runs it, so it needs no administrator. build/windows.sh gives VERSION, PROGRAM, TERMINAL, PICTURES and OUT,
; and ARM for the one with programs for an ARM chip. The installer itself is the same. Windows translates it there.
;
; NSIS can't handle some things well, like a long PATH or the quarantine. Oopsdex.exe does them, see setup.go.
Unicode true
!ifdef TRY_X64 ; only to look at the pages on a system that can't start programs with 32 bits
  Target amd64-unicode
!endif
SetCompressor /SOLID lzma
ManifestDPIAware true
ManifestSupportedOS Win10
XPStyle on
SetFont "Segoe UI" 9
!include look.nsh
!include FileFunc.nsh
!include WinVer.nsh
!include x64.nsh
!insertmacro Look ""
!insertmacro Look "un."

Name "Oopsdex"
Caption "Oopsdex Setup"
UninstallCaption "Uninstall Oopsdex"
; Without these, NSIS adds words like ": Completed" to the names of the windows.
SubCaption 3 " "
SubCaption 4 " "
UninstallSubCaption 1 " "
UninstallSubCaption 2 " "
OutFile "${OUT}"
Icon "icon.ico"
UninstallIcon "icon.ico"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\Programs\Oopsdex"
InstallDirRegKey HKCU "Software\Oopsdex" "Folder"
BrandingText " "
ShowInstDetails nevershow
ShowUninstDetails nevershow
AutoCloseWindow true ; only for the installer, see SetAutoClose

VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "Oopsdex"
VIAddVersionKey "FileDescription" "Installs Oopsdex"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "MIT License"
VIAddVersionKey "CompanyName" "ultradevx"

!define UNINSTALL "Software\Microsoft\Windows\CurrentVersion\Uninstall\Oopsdex"
!define CURRENT "Software\Microsoft\Windows\CurrentVersion"
!define RUN "Software\Microsoft\Windows\CurrentVersion\Run"
!define APPROVED "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"
!define NOTICES "Software\Microsoft\Windows\CurrentVersion\Notifications\Settings\Oopsdex"
!define ABOUT "Looks for malware, and watches what is new on your computer"
!define MENU "“Check with Oopsdex” in the right-click menu"
!define PATHS "${CURRENT}\App Paths\Oopsdex.exe" ; for "oopsdex" in the window Run (Win+R)
!define DATA "$LOCALAPPDATA\oopsdex" ; guard.DataFolder
!define SETTINGS "$APPDATA\oopsdex"

Page custom Welcome Welcomed
Page custom Choose Chosen
Page instfiles "" Installing
Page custom Ready Finished
UninstPage custom un.Welcome
UninstPage custom un.Choose un.Chosen
UninstPage custom un.Rules un.RulesChosen
UninstPage instfiles "" un.Removing
UninstPage custom un.Gone

; What somebody chose: 1 or 0
Var Start
Var Menu
Var Icon
Var Terminal
Var Old ; the version that was there before, or ""
Var What ; what somebody wants to do with that one: "again" (repair it, or install this version), "change" or "remove"
Var Open ; open Oopsdex at the end
Var C1 ; the controls of a page
Var C2
Var C3
Var C4

; ---- The installer ----

!define UN "" ; the functions of the pages from here on

Function .onInit
  ${IfNot} ${AtLeastWin10}
  ${OrIfNot} ${RunningX64}
    MessageBox MB_OK|MB_ICONINFORMATION "Oopsdex needs Windows 10 or 11 with 64 bits. This computer has an older one, so nothing was installed." /SD IDOK
    SetErrorLevel 2
    Quit
  ${EndIf}
!ifdef ARM
  ${IfNot} ${IsNativeARM64}
    MessageBox MB_OK|MB_ICONINFORMATION "This Oopsdex is for computers with an ARM chip, and yours has another one. Take Oopsdex-setup.exe instead. Nothing was installed." /SD IDOK
    SetErrorLevel 2
    Quit
  ${EndIf}
!endif
  ReadRegStr $Old HKCU "${UNINSTALL}" "DisplayVersion"
  ${If} $Old != "" ; an update keeps everything as it is
    StrCpy $Start 0
    StrCpy $Menu 0
    StrCpy $Icon 0
    StrCpy $Terminal 0
    ReadRegStr $0 HKCU "${RUN}" "Oopsdex"
    ${If} $0 != ""
      StrCpy $Start 1
    ${EndIf}
    ReadRegStr $0 HKCU "Software\Classes\Directory\shell\Oopsdex\command" ""
    ${If} $0 != ""
      StrCpy $Menu 1
    ${EndIf}
    ${If} ${FileExists} "$DESKTOP\Oopsdex.lnk"
      StrCpy $Icon 1
    ${ElseIfNot} ${Silent}
      ; Did somebody say no to the icon, or did nobody ask yet?
      ReadRegStr $0 HKCU "Software\Oopsdex" "Icon"
      ${If} $0 == ""
        StrCpy $Icon 1
      ${EndIf}
    ${EndIf}
    ${If} ${FileExists} "$INSTDIR\bin\oopsdex.exe"
      StrCpy $Terminal 1
    ${EndIf}
  ${ElseIf} ${Silent} ; nobody could say no, so it only installs the program
    StrCpy $Start 0
    StrCpy $Menu 0
    StrCpy $Icon 0
    StrCpy $Terminal 0
  ${Else}
    StrCpy $Start 1
    StrCpy $Menu 1
    StrCpy $Icon 1
    StrCpy $Terminal 0
  ${EndIf}
  StrCpy $Steps 4
  StrCpy $Open 1
  StrCpy $What "again"
FunctionEnd

Function .onGUIInit
  Call Frame
FunctionEnd

Function Welcome
  Push 1
  Call Page
  ${If} $Old != ""
    Call AlreadyHere
    Return
  ${EndIf}
  ${Says} "Welcome" $Title ${DARK} 10
  ${Says} "This installs Oopsdex. It takes less than a minute." $Body ${DARK} 14
  ${Point} "It scans your computer, your downloads and any file you choose."
  ${Point} "It tells you when something new wants to start by itself."
  ${Point} "It explains each malware in simple words, and shows you step by step what to do."
  ${Says} "Free and open source, with the MIT License. It never collects your data." $Body ${QUIET} 14
  StrCpy $Main "Next"
  StrCpy $Other "Cancel"
  Call Show
FunctionEnd

; AlreadyHere is the first page if Oopsdex is on this computer. Many people start the installer again because something
; doesn't work, or because they look for a way to remove it.
Function AlreadyHere
  ${Says} "Oopsdex is already here" $Title ${DARK} 10
  ${If} $Old == "${VERSION}"
    ${Says} "You have version $Old. What do you want to do?" $Body ${DARK} 18
    ${Choice} RadioButton "Repair it" "If something doesn't work. It puts all files of Oopsdex back. Your settings, the history and the quarantine stay." $C1
  ${Else}
    ${Says} "You have version $Old, and this is ${VERSION}." $Body ${DARK} 18
    ${Choice} RadioButton "Install version ${VERSION}" "In place of the one that you have. Your settings, the history and the quarantine stay." $C1
  ${EndIf}
  ${Choice} RadioButton "Change what is installed" "The start with the computer, the right-click menu, the icon, and the program for the terminal." $C2
  ${Choice} RadioButton "Uninstall it" "It first asks you what happens with the files in the quarantine." $C3
  ${Says} "Nothing changes before you click Next." $Body ${QUIET} 0
  ${If} $What == "change"
    ${NSD_Check} $C2
  ${ElseIf} $What == "remove"
    ${NSD_Check} $C3
  ${Else}
    ${NSD_Check} $C1
  ${EndIf}
  StrCpy $Main "Next"
  StrCpy $Other "Cancel"
  Call Show
FunctionEnd

Function Welcomed
  ${If} $Old == ""
    Return
  ${EndIf}
  StrCpy $What "again"
  ${NSD_GetState} $C2 $0
  ${If} $0 = 1
    StrCpy $What "change"
  ${EndIf}
  ${NSD_GetState} $C3 $0
  ${If} $0 = 1
    StrCpy $What "remove"
    ${IfNot} ${FileExists} "$INSTDIR\Uninstall.exe"
      MessageBox MB_OK|MB_ICONINFORMATION "The program that removes Oopsdex is missing. Choose the first answer here. Then start this installer again, and Uninstall works."
      Abort
    ${EndIf}
    Exec '"$INSTDIR\Uninstall.exe"'
    Quit
  ${EndIf}
FunctionEnd

Function Choose
  ${If} $Old != ""
  ${AndIf} $What == "again" ; everything stays as it is, so there is nothing to ask
    ${IfNot} ${FileExists} "$DESKTOP\Oopsdex.lnk"
      StrCpy $Icon 0
    ${EndIf}
    Abort
  ${EndIf}
  Push 2
  Call Page
  ${Says} "What do you want?" $Title ${DARK} 14
  ${Choice} CheckBox "Start with the computer" "So it watches from the beginning." $C1
  ${Choice} CheckBox "${MENU}" "To check a file before you open it." $C2
  ${Choice} CheckBox "An icon on the desktop" "" $C3
  ${Choice} CheckBox "Also the program for the terminal" "For developers: oopsdex" $C4
  ${NSD_SetState} $C1 $Start
  ${NSD_SetState} $C2 $Menu
  ${NSD_SetState} $C3 $Icon
  ${NSD_SetState} $C4 $Terminal
  StrCpy $Main "Install"
  ${If} $Old == "${VERSION}"
    StrCpy $Main "Change"
  ${EndIf}
  StrCpy $Other "Back"
  Call Show
FunctionEnd

Function Chosen
  ${NSD_GetState} $C1 $Start
  ${NSD_GetState} $C2 $Menu
  ${NSD_GetState} $C3 $Icon
  ${NSD_GetState} $C4 $Terminal
FunctionEnd

Function Installing
  Push 3
  Call Step
  StrCpy $Main "Installing Oopsdex"
  ${If} $Old == "${VERSION}"
    StrCpy $Main "Repairing Oopsdex"
    ${If} $What == "change"
      StrCpy $Main "Changing Oopsdex"
    ${EndIf}
  ${EndIf}
  StrCpy $Other "While you wait: Oopsdex shows you in simple words what each malware does. Our handbook explains more than 1,000 of them."
  Call Working
FunctionEnd

Function Ready
  Push 4
  Call Page
  ${If} $Old == "${VERSION}"
  ${AndIf} $What == "again"
    ${Says} "Oopsdex is repaired" $Title ${DARK} 10
    ${Says} "All its files are new, and your settings are the same as before." $Body ${DARK} 10
    ${Says} "Does something still not work? Open Oopsdex, go to Settings, then About, and click “Check Oopsdex”. It tells you what is wrong." $Body ${QUIET} 14
  ${Else}
    ${Says} "Oopsdex is ready" $Title ${DARK} 10
    ${Says} "It's installed only for you, so no administrator was needed." $Body ${DARK} 14
  ${EndIf}
  ${If} ${FileExists} "${SETTINGS}\app.json"
    ${Choice} CheckBox "Open Oopsdex" "" $C1
  ${Else}
    ${Choice} CheckBox "Open Oopsdex and do the first scan" "It guides you through it in four short steps." $C1
  ${EndIf}
  ${NSD_SetState} $C1 $Open
  StrCpy $Main "Finish"
  StrCpy $Other ""
  Call Show
FunctionEnd

Function Finished
  ${NSD_GetState} $C1 $Open
  ${If} $Open = 1
    Exec '"$INSTDIR\Oopsdex.exe"'
  ${EndIf}
FunctionEnd

; Asks an open Oopsdex to end by itself, and waits until its file is free. 10 seconds are enough for
; both. Without a limit, an Oopsdex that hangs would also stop the installer.
!macro CloseOopsdex un
Function ${un}CloseOopsdex
  ${If} ${FileExists} "$INSTDIR\Oopsdex.exe"
    nsExec::Exec /TIMEOUT=10000 '"$INSTDIR\Oopsdex.exe" --quit'
    Pop $0
    ${ForEach} $0 1 20 + 1
      ClearErrors
      FileOpen $1 "$INSTDIR\Oopsdex.exe" a
      ${IfNot} ${Errors}
        FileClose $1
        ${ExitFor}
      ${EndIf}
      Sleep 500
    ${Next}
  ${EndIf}
FunctionEnd
!macroend
!insertmacro CloseOopsdex ""
!insertmacro CloseOopsdex "un."

; WebView2 shows the window. It is a part of Windows 11, and Windows 10 gets it through updates.
Function AskForWebView2
  !define WEBVIEW2 "Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
  ReadRegStr $0 HKLM "SOFTWARE\WOW6432Node\${WEBVIEW2}" "pv"
  ${If} $0 == ""
    ReadRegStr $0 HKCU "Software\${WEBVIEW2}" "pv"
  ${EndIf}
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    MessageBox MB_YESNO|MB_ICONINFORMATION "Oopsdex needs WebView2, a part of Windows that is missing here. Open the page of Microsoft to get it?" /SD IDNO IDNO skip
      ExecShell "open" "https://go.microsoft.com/fwlink/p/?LinkId=2124703"
    skip:
  ${EndIf}
FunctionEnd

; Word gives "on" or "off" for a choice.
!macro Word out choice
  ${If} ${choice} = 1
    StrCpy ${out} "on"
  ${Else}
    StrCpy ${out} "off"
  ${EndIf}
!macroend

Section
  SetDetailsPrint none
  !ifdef TRY_DPI
    Sleep 3000 ; for the picture
  !endif
  Call CloseOopsdex
  SetOutPath "$INSTDIR"
  File "/oname=Oopsdex.exe" "${PROGRAM}"
  ${If} $Terminal = 1
    SetOutPath "$INSTDIR\bin"
    File "/oname=oopsdex.exe" "${TERMINAL}"
    SetOutPath "$INSTDIR"
  ${Else}
    Delete "$INSTDIR\bin\oopsdex.exe"
    RMDir "$INSTDIR\bin"
  ${EndIf}
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  ; The search of Windows finds what is in the Start menu.
  CreateShortcut "$SMPROGRAMS\Oopsdex.lnk" "$INSTDIR\Oopsdex.exe" "" "" 0 SW_SHOWNORMAL "" "${ABOUT}"
  CreateShortcut "$SMPROGRAMS\Uninstall Oopsdex.lnk" "$INSTDIR\Uninstall.exe" "" "" 0 SW_SHOWNORMAL "" "Removes Oopsdex from this computer"
  ${If} $Icon = 1
    CreateShortcut "$DESKTOP\Oopsdex.lnk" "$INSTDIR\Oopsdex.exe" "" "" 0 SW_SHOWNORMAL "" "${ABOUT}"
  ${Else}
    Delete "$DESKTOP\Oopsdex.lnk"
  ${EndIf}

  WriteRegStr HKCU "Software\Oopsdex" "Folder" "$INSTDIR"
  ${If} $Old == ""
  ${OrIf} $What == "change" ; otherwise, nobody was asked about it
    ${IfNot} ${Silent}
      WriteRegStr HKCU "Software\Oopsdex" "Icon" $Icon ; for the next update
    ${EndIf}
  ${EndIf}
  WriteRegStr HKCU "${PATHS}" "" "$INSTDIR\Oopsdex.exe"
  WriteRegStr HKCU "${PATHS}" "Path" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL}" "DisplayName" "Oopsdex"
  WriteRegStr HKCU "${UNINSTALL}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTALL}" "DisplayIcon" "$INSTDIR\Oopsdex.exe"
  WriteRegStr HKCU "${UNINSTALL}" "Publisher" "ultradevx"
  WriteRegStr HKCU "${UNINSTALL}" "Comments" "${ABOUT}"
  WriteRegStr HKCU "${UNINSTALL}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL}" "URLInfoAbout" "https://oopsdex.com"
  WriteRegStr HKCU "${UNINSTALL}" "URLUpdateInfo" "https://oopsdex.com/install/"
  WriteRegStr HKCU "${UNINSTALL}" "HelpLink" "https://github.com/ultradevx/oopsdex/issues/new/choose"
  WriteRegStr HKCU "${UNINSTALL}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNINSTALL}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTALL}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL}" "NoRepair" 1
  SectionGetSize 0 $0
  WriteRegDWORD HKCU "${UNINSTALL}" "EstimatedSize" $0

  ; Windows shows the new icons at once.
  System::Call 'shell32::SHChangeNotify(i 0x8000000, i 0, p 0, p 0)'

  Delete "${DATA}\READ ME.txt" ; an earlier uninstaller explained the quarantine there
  !insertmacro Word $1 $Start
  !insertmacro Word $2 $Menu
  !insertmacro Word $3 $Terminal
  nsExec::Exec /TIMEOUT=20000 '"$INSTDIR\Oopsdex.exe" --setup=start:$1,menu:$2,terminal:$3'
  Pop $0
  ${If} $0 != 0
    MessageBox MB_OK|MB_ICONINFORMATION "Oopsdex is installed, but Windows didn't take all of your choices. You can choose them again on the page Settings of Oopsdex." /SD IDOK
  ${EndIf}
  Call AskForWebView2
  ${If} ${Silent} ; Oopsdex updates itself with /S /OPEN, see internal/newer
    ${GetParameters} $0
    ClearErrors
    ${GetOptions} $0 "/OPEN" $1
    ${IfNot} ${Errors}
      Exec '"$INSTDIR\Oopsdex.exe"'
    ${EndIf}
  ${EndIf}
SectionEnd

; ---- The uninstaller ----

!undef UN
!define UN "un."

Var Kept ; how many files are in the quarantine, or "?" if nobody knows
Var Files ; what should happen to them: "delete", "back" or "keep"
Var Settings ; also delete the settings and the history: 1 or 0
Var Known ; also delete the list of known programs
Var Rules ; how many rules of Oopsdex Windows has: what it asks, and the programs that it blocks
Var RulesBack ; take them back: 1 or 0
Var Rest ; what is still there at the end

Function un.onInit
  StrCpy $Steps 3
  StrCpy $Settings 1
  StrCpy $Known 0
  StrCpy $Rules 0
  StrCpy $RulesBack 1
  StrCpy $Files "delete"
  ${If} ${Silent}
    StrCpy $Files "keep" ; nobody can answer
    StrCpy $RulesBack 0
  ${EndIf}
  StrCpy $Kept "?"
  ${If} ${FileExists} "$INSTDIR\Oopsdex.exe"
    nsExec::Exec /TIMEOUT=20000 '"$INSTDIR\Oopsdex.exe" --kept'
    Pop $0
    ${If} $0 != "error"
    ${AndIf} $0 != "timeout"
    ${AndIf} $0 >= 0
      StrCpy $Kept $0
    ${EndIf}
    nsExec::Exec /TIMEOUT=20000 '"$INSTDIR\Oopsdex.exe" --control-left'
    Pop $0
    ${If} $0 != "error"
    ${AndIf} $0 != "timeout"
    ${AndIf} $0 > 0
      StrCpy $Rules $0
    ${EndIf}
  ${ElseIfNot} ${FileExists} "${DATA}\quarantine\*.kept"
    StrCpy $Kept 0
  ${EndIf}
  ${If} $Kept == "?"
    StrCpy $Files "keep"
  ${EndIf}
FunctionEnd

Function un.onGUIInit
  Call un.Frame
FunctionEnd

Function un.Welcome
  Push 1
  Call un.Page
  ${Says} "Remove Oopsdex?" $Title ${DARK} 10
  ${Says} "After that, nobody watches your downloads and what starts by itself. Your antivirus program stays on." $Body ${DARK} 14
  ${Says} "This goes away completely" $Bold ${DARK} 8
  ${Point} "The program and its icons"
  ${Point} "The start with the computer"
  ${Point} "${MENU}"
  ${If} ${FileExists} "$INSTDIR\bin\oopsdex.exe"
    ${Point} "The program for the terminal"
  ${EndIf}
  StrCpy $Main "Next"
  StrCpy $Other "Cancel"
  Call un.Show
FunctionEnd

Function un.Choose
  Push 2
  Call un.Page
  StrCpy $C1 0
  ${If} $Kept == "?"
    ${Says} "Your files" $Title ${DARK} 10
    ${Says} "Oopsdex can't read its quarantine. If files are in there, they stay." $Body ${DARK} 14
  ${ElseIf} $Kept = 0
    ${Says} "Your history and settings" $Title ${DARK} 10
    ${Says} "No file is in the quarantine. What else should go away?" $Body ${DARK} 14
  ${Else}
    ${If} $Kept = 1
      ${Says} "1 file is in the quarantine" $Title ${DARK} 10
      ${Says} "It was moved away because it can be dangerous. What should happen to it?" $Body ${DARK} 14
    ${Else}
      ${Says} "$Kept files are in the quarantine" $Title ${DARK} 10
      ${Says} "They were moved away because they can be dangerous. What should happen to them?" $Body ${DARK} 14
    ${EndIf}
    ${Choice} FirstRadioButton "Delete for good" "The best choice if you don't know what it is." $C1
    ${Choice} AdditionalRadioButton "Bring back to the old place" "Only if you are sure that the warning was wrong." $C2
    ${If} $Files == "back"
      ${NSD_Check} $C2
    ${Else}
      ${NSD_Check} $C1
    ${EndIf}
    ${Px} $R1 ${WIDE}
    ${NSD_CreateLabel} 0 $Y $R1 1 ""
    Pop $0
    SetCtlColors $0 "" ${LINE}
    ${Px} $R0 11
    IntOp $Y $Y + $R0
  ${EndIf}
  ${Choice} CheckBox "Also delete my history and settings" "" $C3
  ${Choice} CheckBox "Also delete the list of programs that I know" "The Oopsdex for the terminal uses this list too." $C4
  ${NSD_AddStyle} $C3 ${WS_GROUP}
  ${NSD_SetState} $C3 $Settings
  ${NSD_SetState} $C4 $Known
  ${If} $Rules = 0
    StrCpy $Main "Uninstall"
  ${Else}
    StrCpy $Main "Next"
  ${EndIf}
  StrCpy $Other "Back"
  Call un.Show
FunctionEnd

Function un.Chosen
  ${NSD_GetState} $C3 $Settings
  ${NSD_GetState} $C4 $Known
  ${If} $C1 <> 0
    StrCpy $Files "delete"
    ${NSD_GetState} $C2 $0
    ${If} $0 = 1
      StrCpy $Files "back"
    ${EndIf}
  ${EndIf}
FunctionEnd

; Only if somebody has changed something on the pages Rules or Firewall.
Function un.Rules
  ${If} $Rules = 0
    Abort
  ${EndIf}
  Push 2
  Call un.Page
  ${If} $Rules = 1
    ${Says} "1 rule is still in Windows" $Title ${DARK} 10
    ${Says} "You made it with Oopsdex. Windows keeps it, also without Oopsdex. What should happen to it?" $Body ${DARK} 14
  ${Else}
    ${Says} "$Rules rules are still in Windows" $Title ${DARK} 10
    ${Says} "You made them with Oopsdex. Windows keeps them, also without Oopsdex. What should happen to them?" $Body ${DARK} 14
  ${EndIf}
  ${Choice} FirstRadioButton "Take back" "Everything is like before Oopsdex then. Windows asks you once for that." $C1
  ${Choice} AdditionalRadioButton "Leave in Windows" "Blocked programs stay blocked. After that, you change it in Windows itself." $C2
  ${If} $RulesBack = 1
    ${NSD_Check} $C1
  ${Else}
    ${NSD_Check} $C2
  ${EndIf}
  ${Says} "Your users stay like they are." $Body ${QUIET} 14
  StrCpy $Main "Uninstall"
  StrCpy $Other "Back"
  Call un.Show
FunctionEnd

Function un.RulesChosen
  ${NSD_GetState} $C1 $RulesBack
FunctionEnd

Function un.Removing
  Push 2
  Call un.Step
  StrCpy $Main "Removing Oopsdex"
  StrCpy $Other ""
  Call un.Working
FunctionEnd

; TakeBack is before everything else, because Oopsdex still knows then what was there before.
Function un.TakeBack
  ${If} $Rules = 0
  ${OrIf} $RulesBack = 0
    Return
  ${EndIf}
  nsExec::Exec '"$INSTDIR\Oopsdex.exe" --control-back'
  Pop $0
  ${If} $0 == 0
    StrCpy $Rules 0
    Return
  ${EndIf}
  MessageBox MB_YESNO|MB_ICONEXCLAMATION|MB_DEFBUTTON2 "The rules are still in Windows, because Windows didn't take them back. Did you say no when it asked you?$\r$\n$\r$\nRemove Oopsdex anyway? The rules stay in Windows then. If you say no, Oopsdex stays installed." /SD IDYES IDYES anyway
    SetErrorLevel 2
    Quit
  anyway:
FunctionEnd

; Files are what Oopsdex.exe can do: the quarantine, the history, the settings, and the PATH.
Function un.Files
  again:
  StrCpy $2 '"$INSTDIR\Oopsdex.exe" --remove=$Files'
  ${If} $Settings = 1
    StrCpy $2 "$2 --settings"
  ${EndIf}
  ${If} $Known = 1
    StrCpy $2 "$2 --known"
  ${EndIf}
  nsExec::ExecToStack $2
  Pop $Kept
  Pop $1 ; why
  ${If} $Kept == "error"
  ${OrIf} $Kept < 0
    StrCpy $Kept "?"
  ${EndIf}
  ${If} $Kept == 0
  ${OrIf} $Files == "keep"
    Return
  ${EndIf}
  ${If} $Kept == "?"
    StrCpy $0 "Oopsdex can't read its quarantine."
  ${ElseIf} $Kept = 1
    StrCpy $0 "1 file is still in the quarantine. $1"
  ${Else}
    StrCpy $0 "$Kept files are still in the quarantine. $1"
  ${EndIf}
  MessageBox MB_YESNO|MB_ICONEXCLAMATION|MB_DEFBUTTON2 "$0$\r$\n$\r$\nRemove Oopsdex anyway? What is in the quarantine stays there, and nothing can start there. If you say no, Oopsdex stays installed." /SD IDYES IDYES anyway
    SetErrorLevel 2
    Quit
  anyway:
  StrCpy $Files "keep"
  Goto again
FunctionEnd

; WithoutProgram does the simple half of that, if somebody has deleted Oopsdex.exe already.
Function un.WithoutProgram
  ${If} $Settings = 1
    Delete "${SETTINGS}\app.json"
    Delete "${SETTINGS}\control.json"
    Delete "${DATA}\history.jsonl"
  ${EndIf}
  ${If} $Known = 1
    Delete "${SETTINGS}\guard.json"
  ${EndIf}
  RMDir "${SETTINGS}"
  ${If} $Kept == 0
    Delete "${DATA}\quarantine\lock"
    RMDir "${DATA}\quarantine"
    ${IfNot} ${FileExists} "${DATA}\history.jsonl"
      Delete "${DATA}\lock"
    ${EndIf}
  ${EndIf}
FunctionEnd

!macro DeleteEmpty key
  DeleteRegKey /ifnosubkeys /ifnovalues HKCU "${key}"
!macroend

; DeleteOwn <key> <key below or ""> <name> looks at each key in the first one, and deletes the ones where that value is
; the path of Oopsdex.exe, with or without quotes and something after it.
!macro DeleteOwn key below name
  StrCpy $0 0
  ${Do}
    EnumRegKey $1 HKCU "${key}" $0
    ${If} $1 == ""
      ${ExitDo}
    ${EndIf}
    ReadRegStr $2 HKCU "${key}\$1${below}" "${name}"
    StrCpy $3 $2 1
    ${If} $3 == '"'
      StrCpy $2 $2 "" 1
    ${EndIf}
    StrLen $3 "$INSTDIR\Oopsdex.exe"
    StrCpy $2 $2 $3
    ${If} $2 == "$INSTDIR\Oopsdex.exe"
      ClearErrors
      DeleteRegKey HKCU "${key}\$1"
      ${IfNot} ${Errors}
        ${Continue} ; the next one has the same number now
      ${EndIf}
    ${EndIf}
    IntOp $0 $0 + 1
  ${Loop}
!macroend

Section "Uninstall"
  SetDetailsPrint none
  SetAutoClose true ; go on to the last page
  !ifdef TRY_DPI
    Sleep 3000
  !endif
  SetOutPath "$TEMP" ; Windows doesn't delete the folder where a program is
  Call un.CloseOopsdex
  ; The window keeps its files here. Its parts end a moment later than Oopsdex.
  ${ForEach} $0 1 20 + 1
    RMDir /r "${DATA}\WebView2"
    ${IfNot} ${FileExists} "${DATA}\WebView2\*.*"
      ${ExitFor}
    ${EndIf}
    Sleep 500
  ${Next}
  ${If} ${FileExists} "$INSTDIR\Oopsdex.exe"
    Call un.TakeBack
    Call un.Files
  ${Else}
    Call un.WithoutProgram
  ${EndIf}
  RMDir /r "${DATA}\update" ; the download of an update
  RMDir "${DATA}"

  ; The start with the computer, and the right-click menu
  DeleteRegValue HKCU "${RUN}" "Oopsdex"
  DeleteRegValue HKCU "${APPROVED}" "Oopsdex"
  DeleteRegKey HKCU "Software\Classes\*\shell\Oopsdex"
  DeleteRegKey HKCU "Software\Classes\Directory\shell\Oopsdex"
  ; Before Oopsdex, there was maybe no menu at all.
  !insertmacro DeleteEmpty "Software\Classes\*\shell"
  !insertmacro DeleteEmpty "Software\Classes\*"
  !insertmacro DeleteEmpty "Software\Classes\Directory\shell"
  !insertmacro DeleteEmpty "Software\Classes\Directory"
  ; What Windows needs for the notifications
  ReadRegStr $0 HKCU "Software\Classes\AppUserModelId\Oopsdex" "CustomActivator"
  ${If} $0 != ""
    Delete "$TEMP\Oopsdex$0.png"
  ${EndIf}
  SetRegView 64 ; otherwise Windows shows this program another CLSID, the one for programs with 32 bits
  !insertmacro DeleteOwn "Software\Classes\CLSID" "\LocalServer32" ""
  !insertmacro DeleteEmpty "Software\Classes\CLSID"
  SetRegView 32
  DeleteRegKey HKCU "${CURRENT}\PushNotifications\Backup\Oopsdex"
  ; What Windows remembers about the icon near the clock, and about the notice that a new program starts with it
  !insertmacro DeleteOwn "Control Panel\NotifyIconSettings" "" "ExecutablePath"
  DeleteRegValue HKCU "${CURRENT}\RunNotification" "StartupTNotiOopsdex"
  !insertmacro DeleteEmpty "${CURRENT}\RunNotification"
  DeleteRegKey HKCU "Software\Classes\AppUserModelId\Oopsdex"
  !insertmacro DeleteEmpty "Software\Classes\AppUserModelId"
  DeleteRegKey HKCU "${NOTICES}"
  DeleteRegKey HKCU "Software\Oopsdex"
  DeleteRegKey HKCU "${UNINSTALL}"
  DeleteRegKey HKCU "${PATHS}"
  !insertmacro DeleteEmpty "${CURRENT}\App Paths"

  Delete "$DESKTOP\Oopsdex.lnk"
  Delete "$SMPROGRAMS\Oopsdex.lnk"
  Delete "$SMPROGRAMS\Uninstall Oopsdex.lnk"
  Delete "$INSTDIR\bin\oopsdex.exe"
  RMDir "$INSTDIR\bin"
  Delete "$INSTDIR\Oopsdex.exe"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  RMDir "$LOCALAPPDATA\Programs" ; only if it is empty

  ${If} ${Silent}
  ${AndIf} $Rules > 0
    System::Call "kernel32::AttachConsole(i -1)i.r0"
    ${If} $0 <> 0
      System::Call "kernel32::GetStdHandle(i -11)p.r0"
      FileWrite $0 "Rules of Oopsdex are still in Windows. READ ME.txt explains it: ${DATA}$\r$\n"
      System::Call "kernel32::FreeConsole()"
    ${EndIf}
  ${EndIf}
  ${If} ${Silent}
  ${AndIf} $Kept != 0
    ; Only somebody who started it in a terminal sees this. READ ME.txt in the folder says it too.
    System::Call "kernel32::AttachConsole(i -1)i.r0"
    ${If} $0 <> 0
      System::Call "kernel32::GetStdHandle(i -11)p.r0"
      FileWrite $0 "Files are still in the quarantine of Oopsdex: ${DATA}$\r$\n"
    ${EndIf}
  ${EndIf}
SectionEnd

; Line adds a sentence about something that is still there.
!macro Line text
  ${If} $Rest != ""
    StrCpy $Rest "$Rest$\r$\n$\r$\n"
  ${EndIf}
  StrCpy $Rest "$Rest${text}"
!macroend

Function un.Gone
  StrCpy $Rest ""
  ${If} ${FileExists} "$INSTDIR\Oopsdex.exe"
  ${OrIf} ${FileExists} "$INSTDIR\bin\oopsdex.exe"
    !insertmacro Line "A program is still using this folder. Restart the computer, and delete it then: $INSTDIR"
  ${EndIf}
  ${If} $Kept == "?"
    !insertmacro Line "The quarantine is still there: ${DATA}"
  ${ElseIf} $Kept = 1
    !insertmacro Line "1 file is still in the quarantine: ${DATA}"
  ${ElseIf} $Kept > 1
    !insertmacro Line "$Kept files are still in the quarantine: ${DATA}"
  ${EndIf}
  ${If} $Rules > 0
    !insertmacro Line "Your rules are still in Windows. The blocked programs are in its firewall, in the group “Oopsdex”."
  ${EndIf}
  ${If} ${FileExists} "${SETTINGS}\app.json"
  ${OrIf} ${FileExists} "${DATA}\history.jsonl"
    !insertmacro Line "Your history and settings are still here, for the next time."
  ${EndIf}
  ${If} ${FileExists} "${SETTINGS}\guard.json"
    !insertmacro Line "The list of programs that you know is still here. The Oopsdex for the terminal uses it too."
  ${EndIf}

  Push 3
  Call un.Page
  ${Says} "Oopsdex is gone" $Title ${DARK} 10
  ${If} $Rest == ""
    ${Says} "Nothing of it is left on this computer." $Body ${DARK} 14
  ${Else}
    ${Says} "$Rest" $Body ${DARK} 14
  ${EndIf}
  ${Says} "Was something wrong or annoying? Tell us, so we can make it better. This opens our page on GitHub, and nothing is sent by itself." $Body ${QUIET} 14
  ${Px} $R1 110
  ${Px} $R2 33
  ${NSD_CreateButton} 0 $Y $R1 $R2 "Tell us why"
  Pop $C1
  SendMessage $C1 ${WM_SETFONT} $Bold 0
  ${NSD_OnClick} $C1 un.TellWhy
  StrCpy $Main "Finish"
  StrCpy $Other ""
  Call un.Show
FunctionEnd

Function un.TellWhy
  Pop $0
  ExecShell "open" "https://github.com/ultradevx/oopsdex/issues/new/choose"
FunctionEnd
