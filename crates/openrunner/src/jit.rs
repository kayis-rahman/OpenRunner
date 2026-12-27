//! `--jitconfig`: a registration that GitHub made with `generate-jitconfig`.
//!
//! The value is base64 of a JSON object whose keys are file names and whose
//! values are the base64 file contents. `OpenRunner` takes only the three
//! registration files,
//! reads each with the parser that reads it from disk, and refuses the whole
//! value when any other key is present, so a key such as `../x` writes nothing.

use std::collections::BTreeMap;
use std::path::{Path, PathBuf};

use base64::Engine as _;
use base64::engine::general_purpose::STANDARD as BASE64;

use crate::config_store::ConfigStore;
use crate::files::{self, MAX_FILE_BYTES};
use crate::registration::{
    self, CREDENTIALS_FILE, Members, RSA_PARAMS_FILE, RUNNER_FILE, Registration, RegistrationError,
};

/// Names the value in errors, in place of a file path.
pub(crate) const LABEL: &str = "--jitconfig";

/// The keys a JIT config may hold.
const FILES: [&str; 3] = [RUNNER_FILE, CREDENTIALS_FILE, RSA_PARAMS_FILE];

/// Room for the keys, quotes, separators and whitespace of the JSON object.
const JSON_OVERHEAD: u64 = 1024;

/// Length of the base64 text of `bytes` bytes, padding included.
const fn base64_len(bytes: u64) -> u64 {
    bytes.div_ceil(3) * 4
}

/// The longest value accepted: three files of [`MAX_FILE_BYTES`] after both
/// base64 layers. It is checked before anything is decoded.
pub const MAX_JIT_CONFIG_BYTES: u64 = base64_len(3 * base64_len(MAX_FILE_BYTES) + JSON_OVERHEAD);

/// Reads the three registration files out of a JIT config.
///
/// # Errors
///
/// Fails when the value is longer than [`MAX_JIT_CONFIG_BYTES`], a base64
/// layer does not decode, the JSON object holds a key other than the three
/// file names, holds a key twice or lacks a file, a file is larger than
/// [`MAX_FILE_BYTES`] or not UTF-8, or a file fails the checks that
/// [`registration::RegistrationDir::load`] makes.
pub fn decode(value: &str) -> Result<Registration, RegistrationError> {
    decode_with_store(value).map(|(registration, _)| registration)
}

/// [`decode`], with the text of `.runner` and `.credentials` kept in memory
/// for a config refresh.
///
/// # Errors
///
/// Fails as [`decode`] does.
pub fn decode_with_store(value: &str) -> Result<(Registration, ConfigStore), RegistrationError> {
    let label = Path::new(LABEL);
    if value.len() as u64 > MAX_JIT_CONFIG_BYTES {
        return Err(registration::invalid(
            label,
            format!("longer than {MAX_JIT_CONFIG_BYTES} bytes"),
        ));
    }
    let json = String::from_utf8(base64_bytes(label, value)?)
        .map_err(|_| registration::invalid(label, "not UTF-8 text"))?;
    let members: Members<String> =
        serde_json::from_str(&json).map_err(|source| registration::json_error(label, source))?;
    let mut contents = file_map(label, members)?;
    let (mut runner, mut credentials) = (String::new(), String::new());
    let registration = Registration::read_with(|name| {
        let (path, text) = file_text(label, name, contents.remove(name))?;
        match name {
            RUNNER_FILE => runner.clone_from(&text),
            CREDENTIALS_FILE => credentials.clone_from(&text),
            _ => {}
        }
        Ok((path, text))
    })?;
    Ok((registration, ConfigStore::memory(runner, credentials)))
}

/// The texts that give away the credentials of `value`: the value itself,
/// its private key file and each private number of the key. A value that does
/// not decode gives only itself; [`decode`] reports why.
#[must_use]
pub fn secrets(value: &str) -> Vec<String> {
    let mut secrets = vec![value.to_owned()];
    secrets.extend(key_secrets(value).unwrap_or_default());
    secrets
}

/// The members of the private key that the public key does not share.
const PRIVATE_NUMBERS: [&str; 6] = ["d", "p", "q", "dp", "dq", "inverseQ"];

fn key_secrets(value: &str) -> Option<Vec<String>> {
    let label = Path::new(LABEL);
    let json = String::from_utf8(base64_bytes(label, value).ok()?).ok()?;
    let mut members: BTreeMap<String, String> = serde_json::from_str(&json).ok()?;
    let file = members.remove(RSA_PARAMS_FILE)?;
    let text = files::text_from_bytes(label, base64_bytes(label, &file).ok()?).ok()?;
    let numbers: BTreeMap<String, String> = serde_json::from_str(&text).ok()?;
    let mut secrets = vec![file];
    secrets.extend(
        PRIVATE_NUMBERS
            .iter()
            .filter_map(|name| numbers.get(*name).cloned()),
    );
    Some(secrets)
}

/// The members keyed by file name. Keys match with case, as file names do
/// on Linux.
fn file_map(
    label: &Path,
    members: Members<String>,
) -> Result<BTreeMap<String, String>, RegistrationError> {
    let mut map = BTreeMap::new();
    for (key, value) in members.0 {
        if !FILES.contains(&key.as_str()) {
            return Err(registration::invalid(
                label,
                format!("{key:?} is not a registration file"),
            ));
        }
        if map.insert(key.clone(), value).is_some() {
            return Err(registration::invalid(label, format!("{key} appears twice")));
        }
    }
    Ok(map)
}

/// The text of one file; its path in errors is `--jitconfig/<name>`.
fn file_text(
    label: &Path,
    name: &str,
    value: Option<String>,
) -> Result<(PathBuf, String), RegistrationError> {
    let path = label.join(name);
    let value = value.ok_or_else(|| registration::invalid(label, format!("{name} is missing")))?;
    let text = files::text_from_bytes(&path, base64_bytes(&path, &value)?)?;
    Ok((path, text))
}

/// Base64 decoding: padding is required and the white space
/// characters space, tab, carriage return and line feed are ignored.
pub(crate) fn base64_bytes(path: &Path, value: &str) -> Result<Vec<u8>, RegistrationError> {
    let compact: String = value
        .chars()
        .filter(|c| !matches!(c, ' ' | '\t' | '\r' | '\n'))
        .collect();
    BASE64
        .decode(compact)
        .map_err(|_| registration::invalid(path, "not base64"))
}

#[cfg(test)]
#[path = "jit_tests.rs"]
pub(crate) mod tests;
