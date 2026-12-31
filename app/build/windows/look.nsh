; The look of the installer and the uninstaller: a picture at the left, the steps at the top, and one
; yellow button. All numbers are points of the screen at 100%, and ${Px} makes them larger for the
; scaling of Windows. The functions are there twice, because the names of the ones of the uninstaller
; must start with "un.".

!include LogicLib.nsh
!include nsDialogs.nsh
!include WinMessages.nsh

!define INK "0F1118"
!define DARK "16171D"
!define QUIET "5B5E69"
!define LINE "D9DADF"
!define RED "FF4B33"
!define GREEN "1F8F45"
!define PAPER "FFFFFF"
!define YELLOW 0x33CFFF ; Windows wants blue, green, red here
!define ON_YELLOW 0x18110F

!define WIDTH 720
!define HEIGHT 440
!define SIDE 250 ; the picture, see side/main.go
!define LEFT 284 ; the texts
!define WIDE 402
!define TOP 50
!define FOOT 376

Var Dpi
Var Dialog ; the page
Var Title ; its fonts
Var Body
Var Bold
Var Mark
Var Y ; how far down the next part of the page begins, in real points
Var Steps ; how many there are
Var Main ; the text of the yellow button
Var Other ; the button next to it: "Cancel", "Back" or ""
Var Bar1
Var Bar2
Var Bar3
Var Bar4

!macro Px out number
  IntOp ${out} ${number} * $Dpi
  IntOp ${out} ${out} / 96
!macroend
!define Px "!insertmacro Px"

; Says <text> <font> <color> <space below>: a text over the whole width of the page. Each part goes below the one
; before, so a longer text or another font moves the rest down.
!macro Says text font color below
  !insertmacro Label 0 ${WIDE} "${text}" ${font} ${color}
  ${Px} $R0 ${below}
  IntOp $Y $Y + $R0
!macroend
!define Says "!insertmacro Says"

; Label <x> <width> <text> <font> <color> is as high as its text.
!macro Label x width text font color
  Push "${text}"
  Push ${font}
  ${Px} $R1 ${width}
  Call ${UN}Height
  ${Px} $R0 ${x}
  ${NSD_CreateLabel} $R0 $Y $R1 $R2 "${text}"
  Pop $R3
  SendMessage $R3 ${WM_SETFONT} ${font} 0
  SetCtlColors $R3 ${color} ${PAPER}
  IntOp $Y $Y + $R2
!macroend

; Point <text>: a line with a green mark
!macro Point text
  StrCpy $R4 $Y
  !insertmacro Label 0 22 "${U+2713}" $Mark ${GREEN}
  StrCpy $Y $R4
  !insertmacro Label 26 376 "${text}" $Body ${DARK}
  ${Px} $R0 11
  IntOp $Y $Y + $R0
!macroend
!define Point "!insertmacro Point"

; Choice <kind> <text> <text below or ""> <variable for the control>
!macro Choice kind text below out
  ${Px} $R1 ${WIDE}
  ${Px} $R2 22
  ${NSD_Create${kind}} 0 $Y $R1 $R2 "${text}"
  Pop ${out}
  SendMessage ${out} ${WM_SETFONT} $Body 0
  SetCtlColors ${out} ${DARK} ${PAPER}
  IntOp $Y $Y + $R2
  !if "${below}" != ""
    !insertmacro Label 21 381 "${below}" $Body ${QUIET}
  !endif
  ${Px} $R0 14
  IntOp $Y $Y + $R0
!macroend
!define Choice "!insertmacro Choice"

; Move <window> <x> <y> <width> <height>
!macro Move window x y width height
  ${Px} $R0 ${x}
  ${Px} $R1 ${y}
  ${Px} $R2 ${width}
  ${Px} $R3 ${height}
  System::Call "user32::SetWindowPos(p ${window}, p 0, i $R0, i $R1, i $R2, i $R3, i 0x14)"
!macroend
!define Move "!insertmacro Move"

; Static <style> <x> <y> <width> <height> <color> <out>: a part of the window itself, for all pages
!macro Static style x y width height color out
  ${Px} $R0 ${x}
  ${Px} $R1 ${y}
  ${Px} $R2 ${width}
  ${Px} $R3 ${height}
  System::Call 'user32::CreateWindowEx(i 0, w "STATIC", w "", i ${style}, i $R0, i $R1, i $R2, i $R3, p $HWNDPARENT, p 0, p 0, p 0)p.s'
  Pop ${out}
  SetCtlColors ${out} "" ${color}
!macroend
!define Static "!insertmacro Static"

!macro Font out size weight name
  ${Px} $R0 ${size}
  System::Call 'gdi32::CreateFont(i -$R0, i 0, i 0, i 0, i ${weight}, i 0, i 0, i 0, i 1, i 0, i 0, i 5, i 0, w "${name}")p.s'
  Pop ${out}
!macroend

!macro Look un
; Frame makes the window before the first page.
Function ${un}Frame
  !ifdef TRY_DPI ; only for pictures of a scaling that this computer doesn't have
    StrCpy $Dpi ${TRY_DPI}
  !else
    System::Call "user32::GetDC(p 0)p.r0"
    System::Call "gdi32::GetDeviceCaps(p r0, i 88)i.s"
    Pop $Dpi
    System::Call "user32::ReleaseDC(p 0, p r0)"
  !endif
  !insertmacro Font $Title 26 700 "Segoe UI"
  !insertmacro Font $Body 15 400 "Segoe UI"
  !insertmacro Font $Bold 15 600 "Segoe UI"
  !insertmacro Font $Mark 15 700 "Segoe UI Symbol"

  ; The window gets larger, and stays in the middle of the screen without the taskbar.
  System::Call "*(i 0, i 0, i 0, i 0)p.r0"
  System::Call "user32::GetWindowRect(p $HWNDPARENT, p r0)"
  System::Call "*$0(i.r1, i.r2, i.r3, i.r4)"
  IntOp $5 $3 - $1
  IntOp $6 $4 - $2
  System::Call "user32::GetClientRect(p $HWNDPARENT, p r0)"
  System::Call "*$0(i, i, i.r3, i.r4)"
  ${Px} $1 ${WIDTH}
  ${Px} $2 ${HEIGHT}
  IntOp $5 $5 - $3
  IntOp $5 $5 + $1
  IntOp $6 $6 - $4
  IntOp $6 $6 + $2
  System::Call "user32::SystemParametersInfo(i 0x30, i 0, p r0, i 0)"
  System::Call "*$0(i.r1, i.r2, i.r3, i.r4)"
  System::Free $0
  IntOp $1 $1 + $3
  IntOp $1 $1 - $5
  IntOp $1 $1 / 2
  IntOp $2 $2 + $4
  IntOp $2 $2 - $6
  IntOp $2 $2 / 2
  ${If} $1 < 0
    StrCpy $1 0
  ${EndIf}
  ${If} $2 < 0
    StrCpy $2 0
  ${EndIf}
  System::Call "user32::SetWindowPos(p $HWNDPARENT, p 0, i r1, i r2, i r5, i r6, i 0x14)"
  SetCtlColors $HWNDPARENT "" ${PAPER}

  ; What NSIS has in its window: only the buttons and the place of the page stay.
  StrCpy $0 0
  ${Do}
    FindWindow $0 "" "" $HWNDPARENT $0
    ${If} $0 = 0
      ${ExitDo}
    ${EndIf}
    ShowWindow $0 ${SW_HIDE}
  ${Loop}
  GetDlgItem $0 $HWNDPARENT 1018
  ${Move} $0 ${LEFT} ${TOP} ${WIDE} 322

  ; The largest picture that isn't too large. Around it is its own color.
  StrCpy $1 100
  ${ForEach} $2 7 1 - 1
    ${Select} $2
      ${Case} 7
        StrCpy $3 300
      ${Case} 6
        StrCpy $3 250
      ${Case} 5
        StrCpy $3 200
      ${Case} 4
        StrCpy $3 175
      ${Case} 3
        StrCpy $3 150
      ${Case} 2
        StrCpy $3 125
      ${Case} 1
        StrCpy $3 100
    ${EndSelect}
    IntOp $4 $3 * 96
    IntOp $4 $4 / 100
    ${If} $4 <= $Dpi
      StrCpy $1 $3
      ${ExitFor}
    ${EndIf}
  ${Next}
  InitPluginsDir
  ${Select} $1
    ${Case} 100
      File "/oname=$PLUGINSDIR\side.bmp" "${PICTURES}/side-100.bmp"
    ${Case} 125
      File "/oname=$PLUGINSDIR\side.bmp" "${PICTURES}/side-125.bmp"
    ${Case} 150
      File "/oname=$PLUGINSDIR\side.bmp" "${PICTURES}/side-150.bmp"
    ${Case} 175
      File "/oname=$PLUGINSDIR\side.bmp" "${PICTURES}/side-175.bmp"
    ${Case} 200
      File "/oname=$PLUGINSDIR\side.bmp" "${PICTURES}/side-200.bmp"
    ${Case} 250
      File "/oname=$PLUGINSDIR\side.bmp" "${PICTURES}/side-250.bmp"
    ${Case} 300
      File "/oname=$PLUGINSDIR\side.bmp" "${PICTURES}/side-300.bmp"
  ${EndSelect}
  ${Static} 0x5000020E 0 0 ${SIDE} ${HEIGHT} ${INK} $0
  System::Call 'user32::LoadImage(p 0, w "$PLUGINSDIR\side.bmp", i 0, i 0, i 0, i 0x10)p.r1'
  SendMessage $0 ${STM_SETIMAGE} 0 $1

  ; The steps, and the line above the buttons
  ${If} $Steps = 3
    ${Static} 0x50000000 284 26 129 4 ${LINE} $Bar1
    ${Static} 0x50000000 420 26 130 4 ${LINE} $Bar2
    ${Static} 0x50000000 557 26 129 4 ${LINE} $Bar3
    StrCpy $Bar4 0
  ${Else}
    ${Static} 0x50000000 284 26 95 4 ${LINE} $Bar1
    ${Static} 0x50000000 386 26 95 4 ${LINE} $Bar2
    ${Static} 0x50000000 488 26 95 4 ${LINE} $Bar3
    ${Static} 0x50000000 590 26 96 4 ${LINE} $Bar4
  ${EndIf}
  ${Static} 0x50000000 ${SIDE} ${FOOT} 470 1 ${LINE} $0
FunctionEnd

; Height puts the height of a text into $R2. The text and its font are on the stack, and the width is in $R1.
Function ${un}Height
  Exch $1 ; the font
  Exch
  Exch $0 ; the text
  Push $2
  Push $3
  Push $4
  System::Call "*(i 0, i 0, i $R1, i 0)p.r2"
  System::Call "user32::GetDC(p 0)p.r3"
  System::Call "gdi32::SelectObject(p r3, p r1)p.r4"
  System::Call "user32::DrawText(p r3, w r0, i -1, p r2, i 0xC10)" ; with more than one line, only measure, and & is a normal letter
  System::Call "gdi32::SelectObject(p r3, p r4)"
  System::Call "user32::ReleaseDC(p 0, p r3)"
  System::Call "*$2(i, i, i, i.R2)"
  System::Free $2
  Pop $4
  Pop $3
  Pop $2
  Pop $0
  Pop $1
FunctionEnd

; Step colors the lines at the top. The number is on the stack.
Function ${un}Step
  Pop $0
  SetCtlColors $Bar1 "" ${RED}
  ${If} $0 >= 2
    SetCtlColors $Bar2 "" ${RED}
  ${Else}
    SetCtlColors $Bar2 "" ${LINE}
  ${EndIf}
  ${If} $0 >= 3
    SetCtlColors $Bar3 "" ${RED}
  ${Else}
    SetCtlColors $Bar3 "" ${LINE}
  ${EndIf}
  ${If} $0 >= 4
    SetCtlColors $Bar4 "" ${RED}
    System::Call "user32::InvalidateRect(p $Bar4, p 0, i 1)"
  ${EndIf}
  System::Call "user32::InvalidateRect(p $Bar1, p 0, i 1)"
  System::Call "user32::InvalidateRect(p $Bar2, p 0, i 1)"
  System::Call "user32::InvalidateRect(p $Bar3, p 0, i 1)"
FunctionEnd

; Page makes an empty page. The number of the step is on the stack.
Function ${un}Page
  Call ${un}Step
  nsDialogs::Create 1018
  Pop $Dialog
  ${If} $Dialog == error
    Abort
  ${EndIf}
  SetCtlColors $Dialog "" ${PAPER}
  StrCpy $Y 0
FunctionEnd

; Show draws the buttons and shows the page.
Function ${un}Show
  Call ${un}Buttons
  nsDialogs::Show
FunctionEnd

; Buttons shows the yellow button with the text of $Main, and the one of $Other. Without $Main, there are none.
Function ${un}Buttons
  GetDlgItem $1 $HWNDPARENT 1 ; NSIS goes on with this one,
  GetDlgItem $2 $HWNDPARENT 2 ; cancels with this one, also with Esc and the x of the window,
  GetDlgItem $3 $HWNDPARENT 3 ; and goes back with this one
  ShowWindow $2 ${SW_HIDE}
  ShowWindow $3 ${SW_HIDE}
  ${If} $Main == ""
    ShowWindow $1 ${SW_HIDE}
    ${Move} $3 0 ${HEIGHT} 0 0 ; NSIS shows it again by itself, before the next page comes
    Return
  ${EndIf}
  ${If} $Other != ""
    ${If} $Other == "Cancel"
      StrCpy $3 $2
    ${EndIf}
    SendMessage $3 ${WM_SETFONT} $Bold 0
    SendMessage $3 ${WM_SETTEXT} 0 "STR:$Other"
    ${Move} $3 484 392 100 33
    ShowWindow $3 ${SW_SHOW}
  ${EndIf}
  SendMessage $1 ${WM_SETTEXT} 0 "STR:$Main"
  ${Move} $1 594 392 100 33
  ; The yellow button is still a real button of Windows, for the keyboard and for screen readers. It only
  ; shows a picture in place of its text, because Windows has no other colors for buttons.
  System::Call "user32::GetWindowLong(p r1, i -16)i.r0"
  IntOp $0 $0 | 0x80
  System::Call "user32::SetWindowLong(p r1, i -16, i r0)"
  ${Px} $2 6
  IntOp $4 $R2 - $2
  IntOp $5 $R3 - $2
  System::Call "user32::GetDC(p r1)p.r0"
  System::Call "gdi32::CreateCompatibleDC(p r0)p.r6"
  System::Call "gdi32::CreateCompatibleBitmap(p r0, i r4, i r5)p.r7"
  System::Call "user32::ReleaseDC(p r1, p r0)"
  System::Call "gdi32::SelectObject(p r6, p r7)p.r8"
  System::Call "*(i 0, i 0, i r4, i r5)p.r9"
  System::Call "gdi32::CreateSolidBrush(i ${YELLOW})p.r0"
  System::Call "user32::FillRect(p r6, p r9, p r0)"
  System::Call "gdi32::DeleteObject(p r0)"
  System::Call "gdi32::SetBkMode(p r6, i 1)"
  System::Call "gdi32::SetTextColor(p r6, i ${ON_YELLOW})"
  System::Call "gdi32::SelectObject(p r6, p $Bold)p.r0"
  System::Call 'user32::DrawText(p r6, w "$Main", i -1, p r9, i 0x25)'
  System::Call "gdi32::SelectObject(p r6, p r0)"
  System::Call "gdi32::SelectObject(p r6, p r8)"
  System::Call "gdi32::DeleteDC(p r6)"
  System::Free $9
  SendMessage $1 ${BM_SETIMAGE} 0 $7
  ShowWindow $1 ${SW_SHOW}
FunctionEnd

; Working is the page that installs or removes the files. $Main is its title, and $Other a text below.
Function ${un}Working
  FindWindow $Dialog "#32770" "" $HWNDPARENT
  SetCtlColors $Dialog "" ${PAPER}
  ${Move} $Dialog ${LEFT} ${TOP} ${WIDE} 322
  GetDlgItem $0 $Dialog 1016
  ShowWindow $0 ${SW_HIDE}
  GetDlgItem $0 $Dialog 1027
  ShowWindow $0 ${SW_HIDE}
  GetDlgItem $0 $Dialog 1004
  ${Move} $0 0 78 ${WIDE} 9
  System::Call 'uxtheme::SetWindowTheme(p r0, w " ", w " ")'
  System::Call "user32::GetWindowLong(p r0, i -20)i.r1"
  IntOp $1 $1 & 0xFFFDFFFF ; no frame
  System::Call "user32::SetWindowLong(p r0, i -20, i r1)"
  System::Call "user32::GetWindowLong(p r0, i -16)i.r1"
  IntOp $1 $1 | 1 ; one bar, and not many small ones
  System::Call "user32::SetWindowLong(p r0, i -16, i r1)"
  SendMessage $0 0x409 0 0x334BFF ; the red of the logo
  SendMessage $0 0x2001 0 0xE8E5E3
  GetDlgItem $0 $Dialog 1006 ; NSIS writes there what it does. The names of files help nobody
  ShowWindow $0 ${SW_HIDE}
  ${Px} $R0 0
  ${Px} $R1 ${WIDE}
  ${Px} $R2 36
  System::Call 'user32::CreateWindowEx(i 0, w "STATIC", w "$Main", i 0x50000000, i 0, i 0, i $R1, i $R2, p $Dialog, p 0, p 0, p 0)p.r0'
  SendMessage $0 ${WM_SETFONT} $Title 0
  SetCtlColors $0 ${DARK} ${PAPER}
  ${Px} $R0 42
  ${Px} $R2 24
  System::Call 'user32::CreateWindowEx(i 0, w "STATIC", w "Almost there.", i 0x50000000, i 0, i $R0, i $R1, i $R2, p $Dialog, p 0, p 0, p 0)p.r0'
  SendMessage $0 ${WM_SETFONT} $Body 0
  SetCtlColors $0 ${DARK} ${PAPER}
  ${Px} $R0 104
  ${Px} $R2 90
  System::Call 'user32::CreateWindowEx(i 0, w "STATIC", w "$Other", i 0x50000000, i 0, i $R0, i $R1, i $R2, p $Dialog, p 0, p 0, p 0)p.r0'
  SendMessage $0 ${WM_SETFONT} $Body 0
  SetCtlColors $0 ${QUIET} ${PAPER}
  StrCpy $Main ""
  Call ${un}Buttons
  !ifdef TRY_DPI
    System::Call "user32::UpdateWindow(p $HWNDPARENT)"
  !endif
FunctionEnd
!macroend
