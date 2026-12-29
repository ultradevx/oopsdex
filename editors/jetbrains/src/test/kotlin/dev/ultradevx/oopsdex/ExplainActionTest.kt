package dev.ultradevx.oopsdex

import com.intellij.execution.filters.TextConsoleBuilderFactory
import com.intellij.execution.impl.ConsoleViewImpl
import com.intellij.execution.ui.ConsoleViewContentType
import com.intellij.ide.DataManager
import com.intellij.ide.impl.HeadlessDataManager
import com.intellij.openapi.actionSystem.ActionManager
import com.intellij.openapi.actionSystem.ActionPlaces
import com.intellij.openapi.actionSystem.ActionUiKind
import com.intellij.openapi.actionSystem.AnActionEvent
import com.intellij.openapi.actionSystem.CommonDataKeys
import com.intellij.openapi.actionSystem.DataContext
import com.intellij.openapi.actionSystem.DefaultActionGroup
import com.intellij.openapi.actionSystem.PlatformDataKeys
import com.intellij.openapi.actionSystem.ex.ActionUtil
import com.intellij.openapi.actionSystem.impl.SimpleDataContext
import com.intellij.openapi.progress.EmptyProgressIndicator
import com.intellij.openapi.util.Disposer
import com.intellij.testFramework.fixtures.BasePlatformTestCase
import java.io.File

private const val ERROR = "SQLSTATE[HY000] [2002] Connection refused"

/** The action in the menus of a real IDE without a window. */
class ExplainActionTest : BasePlatformTestCase() {
    private val action get() = ActionManager.getInstance().getAction("Oopsdex.Explain")

    private fun isShown(context: DataContext): Boolean {
        val event = AnActionEvent.createEvent(context, null, ActionPlaces.EDITOR_POPUP, ActionUiKind.POPUP, null)
        ActionUtil.updateAction(action, event)
        return event.presentation.isEnabledAndVisible
    }

    fun testIsInTheMenus() {
        for (menu in listOf("EditorPopupMenu", "ConsoleEditorPopupMenu", "Terminal.ReworkedTerminalContextMenu")) {
            val group = ActionManager.getInstance().getAction(menu) as DefaultActionGroup
            assertTrue(menu, action in group.getChildren(ActionManager.getInstance()))
        }
    }

    fun testReadsTheSelectionInTheEditor() {
        myFixture.configureByText("app.log", "one\n<selection>$ERROR</selection>\n")
        val context = DataManager.getInstance().getDataContext(myFixture.editor.component)
        assertTrue(isShown(context))
        myFixture.editor.selectionModel.removeSelection()
        assertFalse(isShown(context))
    }

    fun testReadsTheSelectionInAConsole() {
        // Without this, a test only knows the editor of myFixture.
        HeadlessDataManager.fallbackToProductionDataManager(testRootDisposable)
        val console = TextConsoleBuilderFactory.getInstance().createBuilder(project).console as ConsoleViewImpl
        Disposer.register(testRootDisposable, console)
        val component = console.component
        console.print("one\n$ERROR\n", ConsoleViewContentType.ERROR_OUTPUT)
        console.flushDeferredText()
        val context = DataManager.getInstance().getDataContext(component)
        assertFalse(isShown(context))
        console.editor!!.selectionModel.setSelection(4, 4 + ERROR.length)
        assertTrue(isShown(context))
    }

    /** The terminal gives its selected text in this way, and no editor. */
    fun testReadsTheSelectionInTheTerminal() {
        val context = SimpleDataContext.builder().add(CommonDataKeys.PROJECT, project)
        assertFalse(isShown(context.build()))
        assertTrue(isShown(context.add(PlatformDataKeys.PREDEFINED_TEXT, ERROR).build()))
    }

    /** With the real program. The workflow builds it from this repo. */
    fun testExplains() {
        val program = findProgram()
        if (program == null && System.getenv("CI") == null) {
            return
        }
        val known = explain("one\n$ERROR", program, EmptyProgressIndicator()) as Answer.Known
        assertEquals("php/laravel/sqlstate-2002-connection-refused", known.findings.single().id)
        assertTrue("DB_HOST" in known.findings.single().fix)
        assertEquals(Answer.Unknown("zorblax"), explain("zorblax", program, EmptyProgressIndicator()))
        // More than fits into the pipe between the two programs.
        val long = "ordinary line\n".repeat(200_000) + ERROR
        assertTrue(explain(long, program, EmptyProgressIndicator()) is Answer.Known)

        assertEquals(Answer.NotInstalled, explain(ERROR, null, EmptyProgressIndicator()))
        val gone = explain(ERROR, File("/nowhere/oopsdex"), EmptyProgressIndicator())
        assertTrue(gone.toString(), gone is Answer.Failed)
    }
}
