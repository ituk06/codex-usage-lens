Unicode True
!include "MUI2.nsh"
!include "x64.nsh"
Name "Codex Usage Lens"
OutFile "../.build/lens/Codex-Usage-Lens-Windows-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\Codex Usage Lens"
RequestExecutionLevel user
SetCompressor /SOLID lzma
!define MUI_ICON "../windows/CodexAccountSwitcher/app.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\CodexUsageLens.exe"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Russian"
Function .onInit
 ${IfNot} ${RunningX64}
 MessageBox MB_OK "64-bit Windows required"
 Abort
 ${EndIf}
FunctionEnd
Section
 SetOutPath "$INSTDIR"
 File "../.build/lens/CodexUsageLens.exe"
 File "../windows/CodexAccountSwitcher/app.ico"
 File "../LICENSE"
 File "THIRD-PARTY.txt"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortcut "$SMPROGRAMS\Codex Usage Lens.lnk" "$INSTDIR\CodexUsageLens.exe" "" "$INSTDIR\app.ico"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\CodexUsageLens" "DisplayName" "Codex Usage Lens"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\CodexUsageLens" "DisplayVersion" "2.2.0"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\CodexUsageLens" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd
Section "Uninstall"
 Delete "$SMPROGRAMS\Codex Usage Lens.lnk"
 Delete "$INSTDIR\CodexUsageLens.exe"
 Delete "$INSTDIR\app.ico"
 Delete "$INSTDIR\LICENSE"
 Delete "$INSTDIR\THIRD-PARTY.txt"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\CodexUsageLens"
SectionEnd
