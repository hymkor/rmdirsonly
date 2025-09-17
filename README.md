# rmdirsonly

**English** / [Japanese](./README_ja.md)

`rmdirsonly` is a command-line tool that **removes empty directories only** under the specified path(s).
It never removes files or non-empty directories, making it a safe choice for cleaning up directory trees.

## Features

* **Removes empty directories only**
  No risk of accidentally deleting files.

* **Recursive processing**
  Directories are scanned from the deepest level, so even nested empty structures are fully removed.

* **Safe by design**
  It is strictly for directory cleanup; file deletion is not implemented.

## Typical use cases

* After running commands like `tar --remove-files`, when files are moved out but empty directories remain.
* When build processes or log outputs leave many empty directories scattered around.
* When you want to tidy up the directory tree without touching any files.

## Usage

```bash
rmdirsonly DIR [DIR...]
```

* You must specify at least one `DIR`.
* Multiple directories can be given.

## Examples

```bash
# Remove empty directories under /tmp
rmdirsonly /tmp

# Process both /var/log and /tmp
rmdirsonly /var/log /tmp
```
