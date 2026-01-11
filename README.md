# Korok

Are you tired of seeing a bunch of untracked files on `git status`?

```bash
> git status
On branch main
Your branch is up to date with 'origin/main'.

Untracked files:
  (use "git add <file>..." to include in what will be committed)
        AGENTS.md
        CLAUDE.md
        docs/
```

You want to commit them, but you can't - your teammates use different tools, it's not your repo, or whatever reasons.

Korok tracks your agent files in a separate git repository (`~/.korok`), invisible to your project's git. Now, you have your peace of mind, and never have to worry those files are accidentally deleted

## Installation

### macOS

```bash
curl -fsSL https://github.com/limouren/korok/releases/latest/download/krk-darwin-$(uname -m | sed 's/x86_64/amd64/') -o krk
chmod +x krk
mv krk ~/.local/bin/
```

Make sure `~/.local/bin` is in your `PATH`.

### Linux

```bash
curl -fsSL https://github.com/limouren/korok/releases/latest/download/krk-linux-$(uname -m | sed 's/x86_64/amd64/' | sed 's/aarch64/arm64/') -o krk
chmod +x krk
mv krk ~/.local/bin/
```

### From source

```bash
go install github.com/limouren/korok@latest
```

## Getting Started

```bash
# Initialize the store
$ krk init
Initialized korok store at /Users/you/.korok

# In your project directory, link agent files
$ cd ~/projects/myapp
$ krk link
  ✓ .cursor
  ✓ AGENTS.md
  ✓ CLAUDE.md

Linked 3 files for project 'myapp'

# Your agent files are now tracked
$ krk status
Project: myapp (linked)

Tracked files:
  ✓ .cursor
  ✓ AGENTS.md
  ✓ CLAUDE.md

$ krk commit
Committed: Update myapp: .cursor, AGENTS.md, CLAUDE.md
```

## Commands

```
krk init [remote]     Initialize store (or clone from remote)
krk link [name]       Link current project to store
krk unlink            Unlink (copies files back)
krk status            Show tracked files
krk diff              Show uncommitted changes
krk commit [-m msg]   Commit changes
krk git push          Push store to remote
krk git pull          Pull from remote
```

## How `krk` Works

1. Moves agent files to `~/.korok/<project>/`
2. Creates symlinks in your project
3. Adds paths to `.git/info/exclude` (local-only, not committed)
