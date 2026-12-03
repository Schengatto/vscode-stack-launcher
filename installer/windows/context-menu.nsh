!define CONTEXT_MENU_VERB "VSCodeStackLauncher"
!define CONTEXT_MENU_LABEL "Open with VS Code Stack Launcher"
!define FOLDER_VERB_KEY "Software\Classes\Directory\shell\${CONTEXT_MENU_VERB}"
!define BACKGROUND_VERB_KEY "Software\Classes\Directory\Background\shell\${CONTEXT_MENU_VERB}"

!macro WriteContextMenuVerb VERB_KEY EXECUTABLE FOLDER_PLACEHOLDER
  WriteRegStr HKCU "${VERB_KEY}" "" "${CONTEXT_MENU_LABEL}"
  WriteRegStr HKCU "${VERB_KEY}" "Icon" "${EXECUTABLE}"
  WriteRegStr HKCU "${VERB_KEY}\command" "" "$\"${EXECUTABLE}$\" --folder $\"${FOLDER_PLACEHOLDER}$\""
!macroend

!macro AddFolderContextMenu EXECUTABLE
  !insertmacro WriteContextMenuVerb "${FOLDER_VERB_KEY}" "${EXECUTABLE}" "%1"
  !insertmacro WriteContextMenuVerb "${BACKGROUND_VERB_KEY}" "${EXECUTABLE}" "%V"
!macroend

!macro RemoveFolderContextMenu
  DeleteRegKey HKCU "${FOLDER_VERB_KEY}"
  DeleteRegKey HKCU "${BACKGROUND_VERB_KEY}"
!macroend
