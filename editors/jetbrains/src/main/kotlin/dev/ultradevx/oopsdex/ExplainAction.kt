package dev.ultradevx.oopsdex

import com.intellij.openapi.actionSystem.ActionUpdateThread
import com.intellij.openapi.actionSystem.AnActionEvent
import com.intellij.openapi.actionSystem.CommonDataKeys
import com.intellij.openapi.actionSystem.PlatformDataKeys
import com.intellij.openapi.progress.ProgressIndicator
import com.intellij.openapi.progress.Task
import com.intellij.openapi.project.DumbAwareAction

/** "Explain with Oopsdex", for the text that is selected in the editor, a console or the terminal. */
class ExplainAction : DumbAwareAction() {
    override fun getActionUpdateThread() = ActionUpdateThread.EDT

    override fun update(e: AnActionEvent) {
        val selected = e.project != null && selection(e) != null
        e.presentation.isEnabled = selected
        e.presentation.isVisible = selected || !e.isFromContextMenu
    }

    override fun actionPerformed(e: AnActionEvent) {
        val project = e.project ?: return
        val error = selection(e) ?: return
        object : Task.Backgroundable(project, "Looking up the error in Oopsdex", true) {
            private lateinit var answer: Answer

            override fun run(indicator: ProgressIndicator) {
                answer = explain(error, findProgram(), indicator)
                indicator.checkCanceled()
            }

            override fun onSuccess() = AnswerWindow.show(project, answer)
        }.queue()
    }

    private fun selection(e: AnActionEvent): String? {
        val editor = e.getData(CommonDataKeys.EDITOR)
        // The terminal is no editor. It has its selected text here.
        val text = if (editor == null) e.getData(PlatformDataKeys.PREDEFINED_TEXT) else editor.selectionModel.getSelectedText(true)
        return text?.takeIf { it.isNotBlank() }
    }
}
