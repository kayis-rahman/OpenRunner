//! Intent: the approved Pi plan's Linux audit. The steps of a job run as the
//! user of the runner and must not read the just-in-time key that the runner
//! got in its environment.
#![cfg(target_os = "linux")]

use std::fs;
use std::io::{ErrorKind, Read};
use std::process::{Command, Stdio};

#[test]
fn another_process_of_the_user_cannot_read_the_environment_of_the_runner() {
    let dir = tempfile::tempdir().unwrap();
    // "configure" asks for its values and waits for the answer.
    let mut runner = Command::new(env!("CARGO_BIN_EXE_openrunner"))
        .arg("configure")
        .env("OPENRUNNER_CONFIG", dir.path().join("config.toml"))
        .env("OPENRUNNER_DATA_DIR", dir.path())
        .env("ACTIONS_RUNNER_INPUT_JITCONFIG", "a-one-job-key")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::inherit())
        .spawn()
        .unwrap();
    // Its first output shows that the program itself runs.
    let mut first = [0];
    let output = runner.stdout.as_mut().unwrap().read_exact(&mut first);

    let read = fs::read(format!("/proc/{}/environ", runner.id()));
    let ended = runner.try_wait().unwrap();
    runner.kill().unwrap();
    runner.wait().unwrap();

    output.unwrap();
    assert_eq!(ended, None, "the runner did not wait for its input");
    assert_eq!(
        read.map_err(|error| error.kind()),
        Err(ErrorKind::PermissionDenied)
    );
}
