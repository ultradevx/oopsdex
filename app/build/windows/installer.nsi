; The installer for Windows. It installs Oopsdex only for the user who runs it, so it needs no
; administrator. build/windows.sh gives VERSION, PROGRAM and OUT.
Unicode true
!include MUI2.nsh
!include LogicLib.nsh

Name "Oopsdex"
OutFile "${OUT}"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\Programs\Oopsdex"
InstallDirRegKey HKCU "Software\Oopsdex" "Folder"
SetCompressor /SOLID lzma
BrandingText "Oopsdex ${VERSION}"

VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "Oopsdex"
VIAddVersionKey "FileDescription" "Installs Oopsdex"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "MIT License"

!define MUI_ICON "icon.ico"
!define MUI_UNICON "icon.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\Oopsdex.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Open Oopsdex"
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

!define UNINSTALL "Software\Microsoft\Windows\CurrentVersion\Uninstall\Oopsdex"
!define RUN "Software\Microsoft\Windows\CurrentVersion\Run"
!define APPROVED "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"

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

Section
  Call CloseOopsdex
  SetOutPath "$INSTDIR"
  File "/oname=Oopsdex.exe" "${PROGRAM}"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Oopsdex.lnk" "$INSTDIR\Oopsdex.exe"

  WriteRegStr HKCU "Software\Oopsdex" "Folder" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL}" "DisplayName" "Oopsdex"
  WriteRegStr HKCU "${UNINSTALL}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTALL}" "DisplayIcon" "$INSTDIR\Oopsdex.exe"
  WriteRegStr HKCU "${UNINSTALL}" "Publisher" "The Oopsdex contributors"
  WriteRegStr HKCU "${UNINSTALL}" "URLInfoAbout" "https://oopsdex.ultradevx.dev"
  WriteRegStr HKCU "${UNINSTALL}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNINSTALL}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTALL}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL}" "NoRepair" 1
  SectionGetSize 0 $0
  WriteRegDWORD HKCU "${UNINSTALL}" "EstimatedSize" $0
  Call AskForWebView2
SectionEnd

Section "Uninstall"
  Call un.CloseOopsdex
  ; The start with the computer
  DeleteRegValue HKCU "${RUN}" "Oopsdex"
  DeleteRegValue HKCU "${APPROVED}" "Oopsdex"
  ; What Windows needs for the notifications
  ReadRegStr $0 HKCU "Software\Classes\AppUserModelId\Oopsdex" "CustomActivator"
  ${If} $0 != ""
    DeleteRegKey HKCU "Software\Classes\CLSID\$0"
    Delete "$TEMP\Oopsdex$0.png"
  ${EndIf}
  DeleteRegKey HKCU "Software\Classes\AppUserModelId\Oopsdex"
  DeleteRegKey HKCU "Software\Oopsdex"
  DeleteRegKey HKCU "${UNINSTALL}"

  Delete "$SMPROGRAMS\Oopsdex.lnk"
  Delete "$INSTDIR\Oopsdex.exe"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  RMDir /r "$LOCALAPPDATA\Oopsdex\WebView2"
  RMDir "$LOCALAPPDATA\Oopsdex"
  ; The answers of the app. The list of known programs next to it stays, because the program for the
  ; terminal uses it too.
  Delete "$APPDATA\oopsdex\app.json"
  RMDir "$APPDATA\oopsdex"
SectionEnd
