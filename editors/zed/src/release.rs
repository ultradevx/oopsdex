//! What the extension needs to know about the releases of Oopsdex.

use zed_extension_api::{Architecture, Os};

/// The start of the folder of each download.
pub const FOLDER: &str = "oopsdex-";

/// The last version without `oopsdex lsp`.
const TOO_OLD: Version = (0, 24, 0);

pub type Version = (u32, u32, u32);

/// Finds the first version in a text, like the one in "oopsdex v0.25.0".
pub fn version(text: &str) -> Option<Version> {
    text.split(|c: char| !c.is_ascii_digit() && c != '.')
        .find_map(|word| {
            let mut numbers = word.split('.').map(|number| number.parse().ok());
            Some((numbers.next()??, numbers.next()??, numbers.next()??))
        })
}

/// Says whether this version has no language server. A program that somebody built from the code
/// says no version, and is new enough.
pub fn is_too_old(text: &str) -> bool {
    version(text).is_some_and(|version| version <= TOO_OLD)
}

/// The file of a release for a computer. `scripts/build-release.sh` gives them their names.
pub fn file_name(system: Os, processor: Architecture) -> Result<String, String> {
    let processor = match processor {
        Architecture::Aarch64 => "arm64",
        Architecture::X8664 => "amd64",
        Architecture::X86 => {
            return Err("Oopsdex has no program for computers with 32 bits".into());
        }
    };
    Ok(match system {
        Os::Mac => format!("oopsdex_darwin_{processor}"),
        Os::Linux => format!("oopsdex_linux_{processor}"),
        Os::Windows => format!("oopsdex_windows_{processor}.exe"),
    })
}

/// Finds the checksum of a file in checksums.txt.
pub fn checksum<'a>(list: &'a str, name: &str) -> Option<&'a str> {
    list.lines().find_map(|line| {
        let (sum, file) = line.split_once(char::is_whitespace)?;
        (file.trim_start().trim_start_matches('*') == name).then_some(sum)
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::{fs, path::Path};

    #[test]
    fn versions() {
        assert_eq!(version("oopsdex v0.25.0\n"), Some((0, 25, 0)));
        assert_eq!(
            version("oopsdex-v1.2.30/oopsdex_linux_amd64"),
            Some((1, 2, 30))
        );
        assert_eq!(version("oopsdex (devel)"), None);
        assert!(is_too_old("oopsdex v0.24.0"));
        assert!(is_too_old("v0.9.9"));
        for new in [
            "v0.24.1",
            "oopsdex v0.25.0",
            "v1.0.0",
            "oopsdex (devel)",
            "",
        ] {
            assert!(!is_too_old(new), "{new}");
        }
    }

    #[test]
    fn files() {
        let name = file_name(Os::Mac, Architecture::Aarch64).unwrap();
        assert_eq!(name, "oopsdex_darwin_arm64");
        let name = file_name(Os::Windows, Architecture::X8664).unwrap();
        assert_eq!(name, "oopsdex_windows_amd64.exe");
        assert!(file_name(Os::Linux, Architecture::X86).is_err());

        let list = "aa11  oopsdex_linux_amd64\nbb22  oopsdex_linux_amd64.deb\ncc33 *oopsdex.exe\n";
        assert_eq!(checksum(list, "oopsdex_linux_amd64"), Some("aa11"));
        assert_eq!(checksum(list, "oopsdex.exe"), Some("cc33"));
        assert_eq!(checksum(list, "oopsdex"), None);
    }

    /// Every kind of file that a check of the handbook reads must be in extension.toml. Zed
    /// doesn't start the language server for the others.
    #[test]
    fn languages() {
        let languages = [
            ("*.blade.php", "Blade"),
            ("*.cjs", "JavaScript"),
            ("*.cs", "CSharp"),
            ("*.dart", "Dart"),
            ("*.dockerfile", "Dockerfile"),
            ("*.erb", "ERB"),
            ("*.go", "Go"),
            ("*.htm", "HTML"),
            ("*.html", "HTML"),
            ("*.java", "Java"),
            ("*.js", "JavaScript"),
            ("*.json", "JSON"),
            ("*.jsx", "JavaScript"),
            ("*.kt", "Kotlin"),
            ("*.kts", "Kotlin"),
            ("*.mjs", "JavaScript"),
            ("*.php", "PHP"),
            ("*.properties", "ini"),
            ("*.ps1", "PowerShell"),
            ("*.py", "Python"),
            ("*.rake", "Ruby"),
            ("*.rb", "Ruby"),
            ("*.rs", "Rust"),
            ("*.sh", "Shell Script"),
            ("*.sql", "SQL"),
            ("*.svelte", "Svelte"),
            ("*.swift", "Swift"),
            ("*.toml", "TOML"),
            ("*.ts", "TypeScript"),
            ("*.tsx", "TSX"),
            ("*.vue", "Vue.js"),
            ("*.xml", "XML"),
            ("*.yaml", "YAML"),
            ("*.yml", "YAML"),
            ("*.rules", "Firebase Rules"),
            ("Dockerfile", "Dockerfile"),
            ("Dockerfile.*", "Dockerfile"),
        ];
        let settings = include_str!("../extension.toml");
        let mut files = Vec::new();
        read(Path::new("../../handbook/security"), &mut files);
        assert!(
            files.len() > 30,
            "found only {} kinds of files",
            files.len()
        );
        for file in files {
            let known = languages
                .iter()
                .find(|(end, _)| *end == file || file.ends_with(end.trim_start_matches('*')));
            match known {
                Some((_, name)) => assert!(
                    settings.contains(&format!("\"{name}\"")),
                    "extension.toml has no {name}, but a check reads {file}"
                ),
                None if file.starts_with(".env") => assert!(settings.contains("\"Env\"")),
                // Zed has no language for these.
                None if [".conf", ".cshtml", ".razor"]
                    .iter()
                    .any(|end| file.ends_with(end)) => {}
                None if file == "*" => {} // the checks for passwords and keys
                None => panic!(
                    "a check reads {file}: add its language to this test and to extension.toml"
                ),
            }
        }
    }

    /// read collects the lines under "files:" of all checks.
    fn read(folder: &Path, files: &mut Vec<String>) {
        for entry in fs::read_dir(folder).unwrap() {
            let path = entry.unwrap().path();
            if path.is_dir() {
                read(&path, files);
                continue;
            }
            let text = fs::read_to_string(&path).unwrap();
            let Some((_, rest)) = text.split_once("\nfiles:") else {
                continue;
            };
            let (first, others) = rest.split_once('\n').unwrap();
            let items = others
                .lines()
                .map_while(|line| line.trim_start().strip_prefix("- "));
            files.extend(
                [first]
                    .into_iter()
                    .chain(items)
                    .map(|file| file.trim().trim_matches(['\'', '"']).to_string())
                    .filter(|file| !file.is_empty()),
            );
        }
    }
}
