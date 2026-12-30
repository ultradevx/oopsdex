package dev.ultradevx.oopsdex

import com.intellij.execution.process.ProcessOutput
import com.intellij.openapi.util.SystemInfo
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File
import java.nio.file.Files

/** The part of the plugin that needs no IDE: it reads what oopsdex prints, and writes the page. */
class PageTest {
    private fun output(code: Int, out: String = "", err: String = "") = ProcessOutput(out, err, code, false, false)

    @Test
    fun readsWhatOopsdexPrints() {
        val known = """[{"id": "node/npm/enoent", "title": "No package.json", "text": "npm ERR! enoent", "count": 2,
            "cause": "Wrong folder.", "fix": "Run `cd app`.", "links": ["https://docs.npmjs.com", "javascript:alert(1)", 3]}, {}, 7]"""
        val finding = Finding(
            "node/npm/enoent", "No package.json", "npm ERR! enoent", "Wrong folder.", "Run `cd app`.",
            listOf("https://docs.npmjs.com"),
        )
        assertEquals(Answer.Known(listOf(finding)), answer("x", output(0, known)))
        assertEquals(Answer.Unknown("x"), answer("x", output(1, "[]\n")))
        assertEquals(Answer.Failed("no such option"), answer("x", output(2, err = "Error: no such option\n")))
        assertEquals(Answer.Failed("Oopsdex stopped with exit code 3."), answer("x", output(3)))
        for (wrong in listOf("", "{}", "Usage: oopsdex")) {
            val message = (answer("x", output(0, wrong)) as Answer.Failed).message
            assertTrue(message, "up to date" in message)
        }
        val late = ProcessOutput().apply { setTimeout() }
        assertEquals(Answer.Failed("Oopsdex took too long and was stopped."), answer("x", late))
    }

    @Test
    fun findsTheProgramOnlyInFullPaths() {
        val folder = Files.createTempDirectory("oopsdex").toFile()
        val program = folder.resolve(if (SystemInfo.isWindows) "oopsdex.exe" else "oopsdex")
        try {
            program.writeText("")
            program.setExecutable(true)
            val relative = folder.relativeTo(File("").absoluteFile).path
            assertEquals(null, findProgram(relative))
            assertEquals(null, findProgram("."))
            assertEquals(null, findProgram(null))
            assertEquals(program, findProgram(listOf("", ".", relative, "/nowhere", folder.path).joinToString(File.pathSeparator)))
        } finally {
            folder.deleteRecursively()
        }
    }

    @Test
    fun writesMarkdown() {
        val cases = mapOf(
            "One\ntwo.\n\nThree." to "<p>One two.</p><p>Three.</p>",
            "Set `<b>` & go" to "<p>Set <code>&lt;b&gt;</code> &amp; go</p>",
            "1. One\n   more\n2. Two" to "<ol><li><p>One more</p></li><li><p>Two</p></li></ol>",
            "1. One\n   - a\n   - b\n2. Two\n\nEnd" to "<ol><li><p>One</p><ul><li><p>a</p></li><li><p>b</p></li></ul>" +
                "</li><li><p>Two</p></li></ol><p>End</p>",
            "1. Run:\n\n   ```sh\n   a\n     b\n   ```\n2. Two" to
                "<ol><li><p>Run:</p><pre>a\n  b</pre></li><li><p>Two</p></li></ol>",
            "" to "",
        )
        for ((text, want) in cases) {
            assertEquals(want, markdown(text))
        }
    }

    @Test
    fun writesThePage() {
        val finding = Finding("security/js/xss", "A <script>", "<img>\n2", "Why", "How", listOf("https://a.test/?a=1&b=2"))
        val page = html(Answer.Known(listOf(finding, finding.copy(id = "node/npm/enoent"))))
        for (part in listOf(
            "<h2>A &lt;script&gt;</h2><p><code>&lt;img&gt;<br>2</code></p><h3>Cause</h3><p>Why</p><h3>Fix</h3><p>How</p>",
            "<a href=\"https://a.test/?a=1&amp;b=2\">",
            "<a href=\"https://oopsdex.ultradevx.dev/security/js/xss/\">",
            "<a href=\"https://oopsdex.ultradevx.dev/errors/node/npm/enoent/\">",
        )) {
            assertTrue(part, part in page)
        }
        val unknown = html(Answer.Unknown("\n<b>odd</b> & new\nsecond"))
        // The error isn't in the address, because an address goes over the internet.
        assertTrue(unknown, "<a href=\"https://oopsdex.ultradevx.dev/errors/\">" in unknown)
        assertFalse(unknown, "odd" in unknown.substringAfter("</code>"))
        assertFalse(unknown, "<b>odd" in unknown)
        assertTrue("oopsdex.ultradevx.dev/install/" in html(Answer.NotInstalled))
    }
}
