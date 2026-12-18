# DriveClone

A desktop app that keeps local folders in sync with Google Drive.

You pick a folder on your computer, pick a folder in your Drive, and choose how they should stay in sync. DriveClone takes care of the rest, either when you ask or automatically on a schedule, while it runs quietly in the system tray.

## Why

Google doesn't ship an official Drive client for Linux, and the existing alternatives are either command-line only or hard to set up. DriveClone puts the power of [rclone](https://rclone.org) behind a simple interface: no config files, no terminal.

## Features

- **Sign in with Google** straight from the app.
- **Folder pairs**: link any local folder to any folder in your Drive, browsing the Drive without leaving the app.
- **Three sync directions** for each pair:
  - **Bidirectional**: changes on either side are carried to the other.
  - **Upload**: the Drive becomes a copy of the local folder.
  - **Download**: the local folder becomes a copy of the Drive.
- **Manual or automatic sync**: sync a folder now, or let it sync on its own at an interval you choose.
- **Sync history**: see when each sync ran, how long it took, and which files were copied, deleted or renamed.
- **Status at a glance**: the state of each folder and your Drive storage usage.
- **Runs in the tray**: closing the window keeps syncing in the background.

## Built with

- [Go](https://go.dev) for the backend
- [rclone](https://rclone.org), used as a library, for talking to Google Drive and running the syncs
- [Wails v3](https://v3.wails.io) for the desktop app
- [Svelte](https://svelte.dev) for the interface
- [SQLite](https://sqlite.org) to store the folders and the sync history
