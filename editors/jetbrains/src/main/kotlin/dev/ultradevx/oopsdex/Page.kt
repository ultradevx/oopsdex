package dev.ultradevx.oopsdex

import com.intellij.openapi.util.text.StringUtil.escapeXmlEntities as escape
import java.net.URLEncoder

const val WEBSITE = "https://oopsdex.ultradevx.dev/"
private const val NEW_ENTRY = "https://github.com/ultradevx/oopsdex/issues/new/choose"

private val listMark = Regex("^( *)([0-9]+\\.|-) ")

/** Writes an answer as HTML for the tool window. */
fun html(answer: Answer): String = when (answer) {
    is Answer.Known -> answer.findings.joinToString("<hr>") { html(it) }
    is Answer.Unknown -> "<h2>Oopsdex doesn't know this error yet</h2>" +
        error(answer.error.trim().lines().take(20)) +
        "<p>Maybe a similar one helps: ${link(search(answer.error), "search the website")}.</p>" +
        "<p>Solved it? Help the next developer and ${link(NEW_ENTRY, "add it")}. Remove passwords, " +
        "keys and personal data before you share an error.</p>"
    is Answer.Failed -> "<h2>Oopsdex couldn't explain it</h2><p>${escape(answer.message)}</p>"
    is Answer.NotInstalled -> "<h2>Oopsdex isn't installed</h2>" +
        "<p>This plugin uses the free program <code>oopsdex</code>, and didn't find it in your " +
        "<code>PATH</code>.</p><p>${link(WEBSITE + "install/", "Install Oopsdex")}, start the IDE again, " +
        "and try it once more.</p>"
}

private fun html(finding: Finding): String {
    val links = finding.links.map { link(it, it) } +
        listOfNotNull(page(finding.id)?.let { link(it, "This error on the Oopsdex website") })
    return "<h2>${escape(finding.title)}</h2>" +
        (if (finding.text.isEmpty()) "" else error(finding.text.lines())) +
        part("Cause", markdown(finding.cause)) +
        part("Fix", markdown(finding.fix)) +
        part("More", links.joinToString("") { "<p>$it</p>" })
}

private fun part(title: String, body: String) = if (body.isEmpty()) "" else "<h3>$title</h3>$body"

/** The address of an entry on the website. */
fun page(id: String): String? = when {
    id.isEmpty() -> null
    id.startsWith("security/") -> "$WEBSITE$id/"
    else -> "${WEBSITE}errors/$id/"
}

/** Searches the website for the first line of an error. */
private fun search(error: String): String {
    val first = error.trim().lines().first().take(100).trim()
    return WEBSITE + "errors/?find=" + URLEncoder.encode(first, Charsets.UTF_8)
}

private fun link(address: String, text: String) = "<a href=\"${escape(address)}\">${escape(text)}</a>"

/** The lines of an error. Unlike in a block of code, a long one goes on in the next line. */
private fun error(lines: List<String>) = "<p><code>${lines.joinToString("<br>") { escape(it) }}</code></p>"

private fun code(text: String) = "<pre>${escape(text)}</pre>"

/**
 * Turns the small part of Markdown that the handbook uses into HTML: paragraphs, lists, `code`
 * and blocks of code. It does the same as website/markdown.go.
 */
fun markdown(text: String): String {
    val out = StringBuilder()
    val open = ArrayDeque<Pair<Int, String>>() // the lists around this line: their indent and tag
    val paragraph = mutableListOf<String>()

    fun flush() {
        if (paragraph.isNotEmpty()) {
            out.append("<p>").append(inline(paragraph.joinToString(" "))).append("</p>")
            paragraph.clear()
        }
    }

    /** Closes the lists that a line with this indent isn't a part of. */
    fun leave(indent: Int) {
        while (open.isNotEmpty() && open.last().first >= indent) {
            out.append("</li></${open.removeLast().second}>")
        }
    }

    val lines = text.lines().iterator()
    while (lines.hasNext()) {
        val line = lines.next().trimEnd()
        val body = line.trimStart(' ')
        val indent = line.length - body.length
        val mark = listMark.find(line)?.groupValues?.get(2)
        when {
            body.startsWith("```") -> {
                flush()
                leave(indent)
                val block = mutableListOf<String>()
                while (lines.hasNext()) {
                    val next = lines.next()
                    if (next.trim().startsWith("```")) break
                    block += next.drop(next.take(indent).takeWhile { it == ' ' }.length)
                }
                out.append(code(block.joinToString("\n")))
            }
            body.isEmpty() -> flush()
            mark != null -> {
                flush()
                leave(indent + 1)
                if (open.lastOrNull()?.first == indent) {
                    out.append("</li><li>")
                } else {
                    val tag = if (mark == "-") "ul" else "ol"
                    open.addLast(indent to tag)
                    out.append("<$tag><li>")
                }
                paragraph += body.drop(mark.length + 1)
            }
            else -> {
                if (paragraph.isEmpty()) leave(indent)
                paragraph += body
            }
        }
    }
    flush()
    leave(0)
    return out.toString()
}

private fun inline(text: String) = text.split("`").withIndex().joinToString("") { (i, part) ->
    if (i % 2 == 1) "<code>${escape(part)}</code>" else escape(part)
}
