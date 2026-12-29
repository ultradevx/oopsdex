//! Oopsdex for Zed. It starts `oopsdex lsp`, the language server that shows possible security
//! problems. The program comes from the computer, or else from the newest release on GitHub.

mod release;

use sha2::{Digest, Sha256};
use std::{env, fs};
use zed_extension_api::{
    self as zed, Command, DownloadedFileType, GithubRelease, GithubReleaseOptions,
    LanguageServerId, LanguageServerInstallationStatus as Status, Result, Worktree,
    settings::LspSettings,
};

struct Oopsdex {
    /// The program that this extension downloaded, so that it only looks for a new one once
    /// after Zed starts.
    downloaded: Option<String>,
}

impl zed::Extension for Oopsdex {
    fn new() -> Self {
        Oopsdex { downloaded: None }
    }

    fn language_server_command(
        &mut self,
        id: &LanguageServerId,
        worktree: &Worktree,
    ) -> Result<Command> {
        // "lsp": { "oopsdex-lsp": { "binary": { "path": "…", "arguments": […] } } }
        let binary = LspSettings::for_worktree(id.as_ref(), worktree)?.binary;
        let (path, arguments) = binary.map_or((None, None), |b| (b.path, b.arguments));
        let command = match path.or_else(|| installed(worktree)) {
            Some(path) => path,
            None => self.download(id)?,
        };
        Ok(Command {
            command,
            args: arguments.unwrap_or_else(|| vec!["lsp".into()]),
            env: worktree.shell_env(),
        })
    }
}

/// Finds the program in the PATH, if it is new enough.
fn installed(worktree: &Worktree) -> Option<String> {
    let path = worktree.which("oopsdex")?;
    let version = Command::new("oopsdex")
        .arg("version")
        .envs(worktree.shell_env())
        .output();
    match version {
        Ok(out) if release::is_too_old(&String::from_utf8_lossy(&out.stdout)) => None,
        _ => Some(path),
    }
}

impl Oopsdex {
    /// Gets the program of the newest release, or the one from last time without internet.
    fn download(&mut self, id: &LanguageServerId) -> Result<String> {
        if let Some(path) = self.downloaded.as_ref().filter(|path| is_file(path)) {
            return Ok(path.clone());
        }
        let (system, processor) = zed::current_platform();
        let name = release::file_name(system, processor)?;
        zed::set_language_server_installation_status(id, &Status::CheckingForUpdate);
        let newest = zed::latest_github_release(
            "ultradevx/oopsdex",
            GithubReleaseOptions {
                require_assets: true,
                pre_release: false,
            },
        );
        let file = match newest.and_then(|newest| get(id, &newest, &name)) {
            Ok(file) => file,
            Err(problem) => last_time(&name).ok_or(problem)?,
        };
        zed::set_language_server_installation_status(id, &Status::None);
        let folder = env::current_dir().map_err(|e| e.to_string())?;
        let path = folder.join(file).to_string_lossy().into_owned();
        self.downloaded = Some(path.clone());
        Ok(path)
    }
}

/// Downloads the file with this name, checks it, and deletes the older ones.
fn get(id: &LanguageServerId, newest: &GithubRelease, name: &str) -> Result<String> {
    if release::is_too_old(&newest.version) {
        return Err(format!(
            "Oopsdex {} has no language server yet, the next version has one",
            newest.version
        ));
    }
    let folder = format!("{}{}", release::FOLDER, newest.version);
    let file = format!("{folder}/{name}");
    if is_file(&file) {
        return Ok(file);
    }
    let address = |name: &str| {
        let asset = newest.assets.iter().find(|asset| asset.name == name);
        asset
            .map(|asset| asset.download_url.clone())
            .ok_or_else(|| format!("Oopsdex {} has no file {name}", newest.version))
    };
    zed::set_language_server_installation_status(id, &Status::Downloading);
    fs::create_dir_all(&folder).map_err(|e| e.to_string())?;
    let list = format!("{folder}/checksums.txt");
    let part = format!("{file}.part"); // so that half a file is never started
    zed::download_file(
        &address("checksums.txt")?,
        &list,
        DownloadedFileType::Uncompressed,
    )?;
    zed::download_file(&address(name)?, &part, DownloadedFileType::Uncompressed)?;

    let list = fs::read_to_string(&list).map_err(|e| e.to_string())?;
    let data = fs::read(&part).map_err(|e| e.to_string())?;
    let sum: String = Sha256::digest(&data)
        .iter()
        .map(|b| format!("{b:02x}"))
        .collect();
    if release::checksum(&list, name) != Some(sum.as_str()) {
        let _ = fs::remove_file(&part);
        return Err(format!(
            "The download of {name} doesn't fit the checksums.txt of Oopsdex {}, so it wasn't started",
            newest.version
        ));
    }
    fs::rename(&part, &file).map_err(|e| e.to_string())?;
    zed::make_file_executable(&file)?;
    for other in folders().into_iter().filter(|other| *other != folder) {
        // On Windows, this fails while another window still uses it. Then the next update does it.
        let _ = fs::remove_dir_all(other);
    }
    Ok(file)
}

/// Finds the newest program from an earlier download.
fn last_time(name: &str) -> Option<String> {
    let mut files: Vec<String> = folders()
        .into_iter()
        .map(|folder| format!("{folder}/{name}"))
        .filter(|file| is_file(file))
        .collect();
    files.sort_by_key(|file| release::version(file));
    files.pop()
}

/// The folders of the downloads, like "oopsdex-v0.25.0".
fn folders() -> Vec<String> {
    let Ok(entries) = fs::read_dir(".") else {
        return Vec::new();
    };
    entries
        .filter_map(|entry| entry.ok()?.file_name().into_string().ok())
        .filter(|name| name.starts_with(release::FOLDER))
        .collect()
}

fn is_file(path: &str) -> bool {
    fs::metadata(path).is_ok_and(|file| file.is_file())
}

zed::register_extension!(Oopsdex);
