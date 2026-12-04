fn main() {
    println!(
        "cargo:rustc-env=TAURI_TARGET_TRIPLE={}",
        std::env::var("TARGET").expect("Cargo must provide TARGET")
    );
    tauri_build::build()
}
