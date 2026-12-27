//! The console of this process and of the processes it starts.

use std::io;
use std::ptr;

use windows_sys::Win32::Foundation::{
    CloseHandle, HANDLE, HANDLE_FLAG_INHERIT, SetHandleInformation,
};
use windows_sys::Win32::System::Console::{
    CTRL_BREAK_EVENT, CTRL_C_EVENT, GenerateConsoleCtrlEvent, GetConsoleProcessList, GetStdHandle,
    STD_ERROR_HANDLE, STD_INPUT_HANDLE, STD_OUTPUT_HANDLE, SetConsoleCP, SetConsoleCtrlHandler,
    SetConsoleOutputCP, SetStdHandle,
};
use windows_sys::core::BOOL;

/// The code page of UTF-8.
const UTF_8: u32 = 65001;

/// A key event that a console sends to its processes.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Key {
    Interrupt,
    Break,
}

/// Makes the console of this process ready for a program that shares it:
/// its text is UTF-8, its keys reach the program and leave this process
/// alone, and the program gets no standard handle that it is not given.
///
/// # Errors
///
/// The keys or the handles could not be set. A code page that cannot be set
/// is no error: the console keeps the one it has.
pub fn prepare() -> io::Result<()> {
    // SAFETY: the call takes no pointer.
    unsafe { SetConsoleCP(UTF_8) };
    // SAFETY: the call takes no pointer.
    unsafe { SetConsoleOutputCP(UTF_8) };
    // A process hands on that it ignores the interrupt key.
    // SAFETY: without a handler the call changes only that state.
    checked(unsafe { SetConsoleCtrlHandler(None, 0) })?;
    // SAFETY: `keep_running` lives as long as the process.
    checked(unsafe { SetConsoleCtrlHandler(Some(keep_running), 1) })?;
    keep_handles()
}

/// Keeps the standard handles of this process from the programs it starts,
/// except where one is given on purpose.
///
/// # Errors
///
/// A handle is not open or could not be set.
pub fn keep_handles() -> io::Result<()> {
    for id in [STD_INPUT_HANDLE, STD_OUTPUT_HANDLE, STD_ERROR_HANDLE] {
        // SAFETY: the call takes no pointer.
        let handle = unsafe { GetStdHandle(id) };
        // SAFETY: a handle that is not open makes the call fail.
        checked(unsafe { SetHandleInformation(handle, HANDLE_FLAG_INHERIT, 0) })?;
    }
    Ok(())
}

/// Sends `key` to every process of the console of this process.
///
/// # Errors
///
/// The key could not be sent.
pub fn send(key: Key) -> io::Result<()> {
    let event = match key {
        Key::Interrupt => CTRL_C_EVENT,
        Key::Break => CTRL_BREAK_EVENT,
    };
    // SAFETY: the call takes no pointer.
    checked(unsafe { GenerateConsoleCtrlEvent(event, 0) })
}

/// Whether the process `pid` shares the console of this process. A program
/// that just started is not in the console yet, and gets no key before.
///
/// # Errors
///
/// The console did not tell its processes.
pub fn shares(pid: u32) -> io::Result<bool> {
    let mut found = vec![0; 16];
    loop {
        let size = u32::try_from(found.len()).map_err(io::Error::other)?;
        // SAFETY: `found` is writable for `size` ids.
        let count = unsafe { GetConsoleProcessList(found.as_mut_ptr(), size) };
        if count == 0 {
            return Err(io::Error::last_os_error());
        }
        let count = usize::try_from(count).map_err(io::Error::other)?;
        if count <= found.len() {
            return Ok(found[..count].contains(&pid));
        }
        found.resize(count, 0);
    }
}

/// Closes the standard output and the standard error of this process, so
/// they end when the programs that share them close theirs.
pub fn close_output() {
    let handles = [STD_OUTPUT_HANDLE, STD_ERROR_HANDLE].map(|id| {
        // SAFETY: the call takes no pointer.
        let handle = unsafe { GetStdHandle(id) };
        // SAFETY: no handle is a valid value here.
        unsafe { SetStdHandle(id, ptr::null_mut()) };
        handle
    });
    for handle in distinct(handles) {
        // SAFETY: nothing finds the handle any more after the calls above.
        unsafe { CloseHandle(handle) };
    }
}

/// Each handle once. Standard output and standard error can be one handle,
/// and closing it again could close another handle that took its value.
fn distinct([first, second]: [HANDLE; 2]) -> impl Iterator<Item = HANDLE> {
    std::iter::once(first).chain((second != first).then_some(second))
}

/// Takes the two keys, so they do not end this process.
unsafe extern "system" fn keep_running(event: u32) -> BOOL {
    BOOL::from(matches!(event, CTRL_C_EVENT | CTRL_BREAK_EVENT))
}

fn checked(done: BOOL) -> io::Result<()> {
    if done == 0 {
        return Err(io::Error::last_os_error());
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::{HANDLE, distinct, ptr};

    /// Security audit finding 12: one handle is closed once.
    #[test]
    fn a_handle_of_both_outputs_is_closed_once() {
        let one: HANDLE = ptr::without_provenance_mut(4);
        let other: HANDLE = ptr::without_provenance_mut(8);
        assert_eq!(distinct([one, one]).collect::<Vec<_>>(), [one]);
        assert_eq!(distinct([one, other]).collect::<Vec<_>>(), [one, other]);
    }
}
