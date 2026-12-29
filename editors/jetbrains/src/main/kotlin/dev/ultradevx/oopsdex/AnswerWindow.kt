package dev.ultradevx.oopsdex

import com.intellij.ide.BrowserUtil
import com.intellij.openapi.project.DumbAware
import com.intellij.openapi.project.Project
import com.intellij.openapi.wm.ToolWindow
import com.intellij.openapi.wm.ToolWindowFactory
import com.intellij.openapi.wm.ToolWindowManager
import com.intellij.ui.components.JBScrollPane
import com.intellij.util.ui.HTMLEditorKitBuilder
import com.intellij.util.ui.JBUI
import javax.swing.JEditorPane
import javax.swing.event.HyperlinkEvent

private const val WELCOME = "<h2>Explain an error</h2>" +
    "<p>Select an error in the editor, the console or the terminal, right-click it, and choose " +
    "<b>Explain with Oopsdex</b>. The cause and the fix come here.</p>"

/** The tool window with the cause and the fix. */
class AnswerWindow : ToolWindowFactory, DumbAware {
    override fun createToolWindowContent(project: Project, toolWindow: ToolWindow) {
        val page = JEditorPane().apply {
            editorKit = HTMLEditorKitBuilder().withWordWrapViewFactory().build()
            isEditable = false
            border = JBUI.Borders.empty(8, 12)
            addHyperlinkListener { e ->
                if (e.eventType == HyperlinkEvent.EventType.ACTIVATED) {
                    e.url?.let { BrowserUtil.browse(it) }
                }
            }
            text = WELCOME
        }
        val manager = toolWindow.contentManager
        val content = manager.factory.createContent(JBScrollPane(page), null, false)
        content.isCloseable = false
        content.preferredFocusableComponent = page
        manager.addContent(content)
    }

    companion object {
        fun show(project: Project, answer: Answer) {
            val window = ToolWindowManager.getInstance(project).getToolWindow("Oopsdex") ?: return
            window.activate {
                val page = window.contentManager.getContent(0)?.preferredFocusableComponent as? JEditorPane
                page?.text = html(answer)
                page?.caretPosition = 0
            }
        }
    }
}
