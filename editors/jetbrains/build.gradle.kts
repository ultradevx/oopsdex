import org.gradle.api.tasks.testing.logging.TestExceptionFormat
import org.jetbrains.intellij.platform.gradle.IntelliJPlatformType
import org.jetbrains.intellij.platform.gradle.TestFrameworkType
import org.jetbrains.kotlin.gradle.dsl.JvmDefaultMode
import org.jetbrains.kotlin.gradle.dsl.KotlinVersion

plugins {
    id("org.jetbrains.kotlin.jvm")
    id("org.jetbrains.intellij.platform")
}

version = "0.1.0"

dependencies {
    testImplementation("junit:junit:4.13.2")
    intellijPlatform {
        // The oldest version that the plugin supports. Newer ones can do everything this one can.
        intellijIdea("2025.3")
        bundledPlugin("org.jetbrains.plugins.terminal")
        testFramework(TestFrameworkType.Platform)
    }
}

kotlin {
    jvmToolchain(21)
    compilerOptions {
        // The IDE brings its own library of Kotlin, and 2025.3 has this one.
        apiVersion = KotlinVersion.KOTLIN_2_2
        // Without this, the compiler adds old methods of the IDE that will be removed.
        jvmDefault = JvmDefaultMode.NO_COMPATIBILITY
        allWarningsAsErrors = true
    }
}

tasks.test {
    testLogging.exceptionFormat = TestExceptionFormat.FULL
}

intellijPlatform {
    pluginConfiguration {
        ideaVersion {
            sinceBuild = "253"
            untilBuild = provider { null } // also in the versions that come later
        }
    }
    pluginVerification {
        ides {
            create(IntelliJPlatformType.IntellijIdea, "2026.3.2")
            create(IntelliJPlatformType.PhpStorm, "2026.3.2")
        }
    }
}
