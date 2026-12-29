# Oopsdex for JetBrains IDEs

Select an error in the editor, the console or the terminal, right-click it, and choose **Explain
with Oopsdex**. A window on the right shows the cause and the fix from the
[Oopsdex handbook](https://oopsdex.ultradevx.dev/).

It works in IntelliJ IDEA, PhpStorm, PyCharm, WebStorm and the other JetBrains IDEs from version
2025.3. It only starts the program `oopsdex` on your computer. Nothing is sent anywhere.

## Install

The plugin isn't on the JetBrains Marketplace yet. Until then:

1. [Install Oopsdex](https://oopsdex.ultradevx.dev/install/). The plugin finds it in your `PATH`.
2. Open the newest run of the [workflow](https://github.com/ultradevx/oopsdex/actions/workflows/jetbrains.yml),
   and download `oopsdex-jetbrains` under **Artifacts**. Unpack it once: there is another ZIP file
   in it.
3. In the IDE, open **Settings → Plugins**, choose **Install Plugin from Disk…** behind the gear,
   and select this second ZIP file.

## Good to know

- To use a shortcut, open **Settings → Keymap** and search for "Explain with Oopsdex".
- If you installed Oopsdex while the IDE was open, start the IDE again. It reads the `PATH` once.
- In a project on another computer or in WSL, the plugin uses the `oopsdex` of the computer where
  the IDE runs.

## Work on it

| File | What is in it |
| --- | --- |
| `ExplainAction.kt` | The entry in the menus. It reads the selected text |
| `Program.kt` | Finds and starts `oopsdex`, and reads the JSON that it prints |
| `Page.kt` | Turns an answer into HTML |
| `AnswerWindow.kt` | The window with the answer |
| `plugin.xml` | Name, description, and the menus. `terminal.xml` has the ones of the terminal |

Open this folder in IntelliJ IDEA. It gets everything else, about 2 GB. The Gradle tasks are:

| Task | What it does |
| --- | --- |
| `runIde` | Starts an IDE with the plugin |
| `test` | Runs the tests. One of them needs `oopsdex` in the `PATH` |
| `buildPlugin` | Makes the ZIP file in `build/distributions` |
| `verifyPlugin` | Looks for problems with the newest IntelliJ IDEA and PhpStorm |

## Publish it

1. Change `version` in `build.gradle.kts`, and merge that.
2. Download the plugin from the workflow, as above.
3. Upload it on the [JetBrains Marketplace](https://plugins.jetbrains.com/). The first time, choose
   **Upload plugin** in the menu of your account. JetBrains looks at each version, which takes
   about two days.
