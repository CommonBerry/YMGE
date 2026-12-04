#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use std::{
    io::{Read, Write},
    net::{TcpListener, TcpStream},
    path::PathBuf,
    process::{Child, Command, Stdio},
    sync::Mutex,
    thread,
    time::{Duration, Instant},
};

use tauri::{Manager, RunEvent, WebviewUrl, WebviewWindowBuilder};

struct StudioProcess(Child);

impl Drop for StudioProcess {
    fn drop(&mut self) {
        let _ = self.0.kill();
        let _ = self.0.wait();
    }
}

fn executable_name(name: &str) -> String {
    if cfg!(windows) {
        format!("{name}.exe")
    } else {
        name.to_owned()
    }
}

/// Bundlers place sidecars beside the desktop executable without the target
/// suffix. Development uses the prepared target-suffixed binaries instead.
fn sidecar_path(name: &str) -> Result<PathBuf, String> {
    let current_exe = std::env::current_exe().map_err(|error| error.to_string())?;
    let executable_dir = current_exe
        .parent()
        .ok_or_else(|| "desktop executable has no parent directory".to_owned())?;
    let bundled = executable_dir.join(executable_name(name));
    if bundled.is_file() {
        return Ok(bundled);
    }

    if cfg!(debug_assertions) {
        let suffix = if cfg!(windows) { ".exe" } else { "" };
        let development = PathBuf::from(env!("CARGO_MANIFEST_DIR"))
            .join("binaries")
            .join(format!("{name}-{}{suffix}", env!("TAURI_TARGET_TRIPLE")));
        if development.is_file() {
            return Ok(development);
        }
    }

    Err(format!(
        "{name} sidecar not found beside {} or in the development binaries directory",
        current_exe.display()
    ))
}

fn examples_path(app: &tauri::AppHandle) -> Result<PathBuf, String> {
    if cfg!(debug_assertions) {
        return Ok(PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("../../../examples"));
    }
    app.path()
        .resource_dir()
        .map(|path| path.join("examples"))
        .map_err(|error| error.to_string())
}

fn wait_until_ready(address: &str, child: &mut Child) -> Result<(), String> {
    let deadline = Instant::now() + Duration::from_secs(15);
    while Instant::now() < deadline {
        if let Some(status) = child.try_wait().map_err(|error| error.to_string())? {
            return Err(format!(
                "Studio sidecar exited before becoming ready: {status}"
            ));
        }
        if let Ok(mut stream) = TcpStream::connect(address) {
            let _ = stream.set_read_timeout(Some(Duration::from_millis(500)));
            let request =
                format!("GET /api/health HTTP/1.1\r\nHost: {address}\r\nConnection: close\r\n\r\n");
            if stream.write_all(request.as_bytes()).is_ok() {
                let mut response = String::new();
                if stream.read_to_string(&mut response).is_ok()
                    && response.starts_with("HTTP/1.1 200")
                    && response.contains("\"ok\":true")
                {
                    return Ok(());
                }
            }
        }
        thread::sleep(Duration::from_millis(50));
    }
    Err("timed out waiting for the Studio sidecar health check".to_owned())
}

fn spawn_studio(app: &tauri::AppHandle) -> Result<(StudioProcess, String), String> {
    // Reserve an ephemeral loopback port, then release it for the Go server.
    // The health check below ensures that no window is shown before readiness.
    let listener = TcpListener::bind("127.0.0.1:0").map_err(|error| error.to_string())?;
    let address = listener
        .local_addr()
        .map_err(|error| error.to_string())?
        .to_string();
    drop(listener);

    let projects = app
        .path()
        .app_data_dir()
        .map_err(|error| error.to_string())?
        .join("projects");
    let mut child = Command::new(sidecar_path("studio")?)
        .args([
            "-addr",
            &address,
            "-bymplay",
            &sidecar_path("bymplay")?.to_string_lossy(),
            "-projects",
            &projects.to_string_lossy(),
            "-examples",
            &examples_path(app)?.to_string_lossy(),
        ])
        .stdin(Stdio::null())
        .stdout(Stdio::inherit())
        .stderr(Stdio::inherit())
        .spawn()
        .map_err(|error| format!("failed to start Studio sidecar: {error}"))?;

    if let Err(error) = wait_until_ready(&address, &mut child) {
        let _ = child.kill();
        let _ = child.wait();
        return Err(error);
    }
    Ok((StudioProcess(child), format!("http://{address}")))
}

fn main() {
    tauri::Builder::default()
        .setup(|app| {
            let (process, url) = spawn_studio(app.handle())?;
            let window = WebviewWindowBuilder::new(
                app,
                "main",
                WebviewUrl::External(url.parse().map_err(|error| {
                    Box::<dyn std::error::Error>::from(format!("invalid Studio URL: {error}"))
                })?),
            )
            .title("YMGE Studio")
            .inner_size(1440.0, 900.0)
            .min_inner_size(1024.0, 640.0)
            .center()
            .build();
            if let Err(error) = window {
                drop(process);
                return Err(error.into());
            }
            app.manage(Mutex::new(Some(process)));
            Ok(())
        })
        .build(tauri::generate_context!())
        .expect("error while building YMGE Studio desktop")
        .run(|app, event| {
            if let RunEvent::Exit = event {
                if let Some(state) = app.try_state::<Mutex<Option<StudioProcess>>>() {
                    if let Ok(mut process) = state.lock() {
                        process.take();
                    }
                }
            }
        });
}
