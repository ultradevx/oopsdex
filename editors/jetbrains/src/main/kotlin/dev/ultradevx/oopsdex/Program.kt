package dev.ultradevx.oopsdex

import com.google.gson.JsonElement
import com.google.gson.JsonObject
import com.google.gson.JsonParseException
import com.google.gson.JsonParser
import com.intellij.execution.ExecutionException
import com.intellij.execution.configurations.GeneralCommandLine
import com.intellij.execution.process.CapturingProcessHandler
import com.intellij.execution.process.ProcessOutput
import com.intellij.openapi.application.ApplicationManager
import com.intellij.openapi.progress.ProgressIndicator
import com.intellij.openapi.util.SystemInfo
import com.intellij.util.EnvironmentUtil
import java.io.File
import java.io.IOException

private const val TIMEOUT = 20_000 // milliseconds

/** An error that the handbook knows, like `oopsdex explain --json` prints it. */
data class Finding(
    val id: String,
    val title: String,
    val text: String,
    val cause: String,
    val fix: String,
    val links: List<String>,
)

/** What came out of one "Explain with Oopsdex". */
sealed interface Answer {
    data class Known(val findings: List<Finding>) : Answer
    data class Unknown(val error: String) : Answer
    data class Failed(val message: String) : Answer
    data object NotInstalled : Answer
}

/**
 * Finds oopsdex in the PATH of the user's shell. Only in full paths: a relative one like "."
 * could start a program that came with somebody's project.
 */
fun findProgram(path: String? = EnvironmentUtil.getValue("PATH")): File? {
    val name = if (SystemInfo.isWindows) "oopsdex.exe" else "oopsdex"
    return path.orEmpty().split(File.pathSeparator)
        .map { File(it.trim().trim('"'), name) }
        .firstOrNull { it.isAbsolute && it.isFile && it.canExecute() }
}

/** Starts oopsdex. The error goes to its standard input, so it is never a part of the command. */
fun explain(error: String, program: File?, indicator: ProgressIndicator): Answer {
    if (program == null) {
        return Answer.NotInstalled
    }
    val command = GeneralCommandLine(program.path, "explain", "--json").withCharset(Charsets.UTF_8)
    val handler = try {
        CapturingProcessHandler.Silent(command)
    } catch (e: ExecutionException) {
        return Answer.Failed(e.message.orEmpty())
    }
    // In the background, because a program that reads nothing would stop this for ever.
    ApplicationManager.getApplication().executeOnPooledThread {
        try {
            handler.process.outputStream.use { it.write(error.toByteArray()) }
        } catch (_: IOException) {
            // It ended before it read everything. Its exit code says why.
        }
    }
    return answer(error, handler.runProcessWithProgressIndicator(indicator, TIMEOUT, true))
}

/** Reads what oopsdex printed. Its exit code is 0 for a known error, and 1 for an unknown one. */
fun answer(error: String, output: ProcessOutput): Answer {
    if (output.isTimeout) {
        return Answer.Failed("Oopsdex took too long and was stopped.")
    }
    if (output.exitCode !in 0..1) {
        val said = output.stderr.trim().removePrefix("Error:").trim()
        return Answer.Failed(said.ifEmpty { "Oopsdex stopped with exit code ${output.exitCode}." })
    }
    val list = try {
        JsonParser.parseString(output.stdout).takeIf { it.isJsonArray }?.asJsonArray
    } catch (_: JsonParseException) {
        null
    } ?: return Answer.Failed("Oopsdex didn't print what the plugin expects. Is it up to date?")
    val findings = list.filterIsInstance<JsonObject>().map(::finding).filter { it.title.isNotEmpty() }
    return if (findings.isEmpty()) Answer.Unknown(error) else Answer.Known(findings)
}

private fun finding(item: JsonObject): Finding {
    fun text(value: JsonElement?) = value?.takeIf { it.isJsonPrimitive }?.asString.orEmpty()
    val links = item["links"]?.takeIf { it.isJsonArray }?.asJsonArray?.map(::text).orEmpty()
    return Finding(
        id = text(item["id"]),
        title = text(item["title"]),
        text = text(item["text"]),
        cause = text(item["cause"]),
        fix = text(item["fix"]),
        links = links.filter { it.startsWith("https://") || it.startsWith("http://") },
    )
}
