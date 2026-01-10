# Korok - Agent Config Manager

A CLI tool to manage agent configuration files (`AGENTS.md`, `CLAUDE.md`, etc.) across multiple projects, storing them in a central git repository while keeping them invisible to other developers.

## Problem

You have agent files that:

1. You want to persist and version control
2. You can't/don't want to commit to client repos
3. Should be invisible to other devs (not even in `.gitignore`)

## Solution

- **Central store**: All agent files live in `~/.korok/` (a git repo)
- **Symlinks**: Project files are symlinks to the store (changes auto-sync)
- **Personal gitignore**: Uses `.git/info/exclude` (per-clone, not tracked)

## CLI Commands

```bash
korok init                 # Create ~/.korok as git repo
korok link [name]          # Link project to store
korok unlink               # Remove symlinks, copy files back
korok status               # Show tracked files status
korok add <file>           # Track a new file
korok rm <file>            # Untrack file (keeps copy in project)
korok list                 # List all managed projects
korok path [project]       # Print store path (for: cd "$(korok path)")

# Git convenience wrappers (run in ~/.korok)
korok diff                 # Show uncommitted changes for current project
korok commit [-m "msg"]    # Commit changes
korok push                 # Push to remote
korok pull                 # Pull from remote
```

## Store Structure

```
~/.korok/
├── .git/
├── config.toml              # Global settings (patterns, etc.)
└── projects/
    └── client-foo/
        ├── AGENTS.md
        ├── .cursor/
        │   └── rules
        └── src/
            └── frontend/
                └── AGENTS.md    # Nested paths preserved
```

The directory structure IS the metadata:

- Directory name = project name
- File existence = file is tracked
- File path = relative path from project root

## Auto-discovered Files

When linking, these patterns are automatically detected:

```
AGENTS.md
CLAUDE.md
.claude/
.cursor/
.github/copilot-instructions.md
.windsurfrules
.aider*
```

## Command Behaviors

### `korok init`

1. Create `~/.korok/` directory
2. Initialize git repository
3. Create default `config.toml`
4. Idempotent (safe to run multiple times)

### `korok link [name]`

1. Detect repo name from `git remote` (or use provided name)
2. Scan project for auto-discoverable files
3. Scan store for existing files for this project
4. For each file (union of both scans):
   - If exists in store with same content → create symlink
   - If exists in store with different content → **prompt interactively**:
     - Keep store version
     - Keep local version
     - Show diff
   - If only in project → move to store, create symlink
   - If only in store → create symlink
5. Update `.git/info/exclude` with tracked files
6. Idempotent

### `korok unlink`

1. For each symlink pointing to store:
   - Copy file content back to project
   - Remove symlink
2. Remove entries from `.git/info/exclude`
3. Does NOT delete files from store

### `korok status`

Display:

- Project name and link status
- Tracked files with status (✓ ok, ! broken symlink, ~ modified)
- Untracked discoverable files
- Store git status (unpushed commits, uncommitted changes)

Example output:

```
Project: client-foo (linked)

Tracked files:
  ✓ AGENTS.md
  ✓ .cursor/rules
  ! src/frontend/AGENTS.md    (symlink broken)

Untracked (discoverable):
  + .github/copilot-instructions.md

Store: 3 commits ahead, 1 file changed
```

### `korok add <file>`

1. If file exists in project:
   - Move to store (preserving relative path)
   - Create symlink
   - Add to `.git/info/exclude`
2. If file doesn't exist:
   - Create empty file in store
   - Create symlink
   - Add to `.git/info/exclude`

### `korok rm <file>`

1. Copy file from store to project
2. Remove symlink
3. Remove from `.git/info/exclude`
4. Optionally delete from store (prompt or flag)

### `korok list`

List all projects in store:

```
client-foo       3 files
client-bar       1 file
personal-proj    5 files
```

### `korok path [project]`

- No argument: print current project's store path
- With argument: print specified project's store path
- Useful for: `cd "$(korok path client-foo)"`

### Git Convenience Wrappers

Thin wrappers that run git commands in `~/.korok`. Users are expected to understand git.

```bash
korok diff              # git -C ~/.korok diff -- projects/<current-project>/
korok commit [-m "..."] # git -C ~/.korok add -A && git commit
korok push              # git -C ~/.korok push
korok pull              # git -C ~/.korok pull
```

For complex operations (rebase, stash, merge conflicts, log), use:

```bash
cd "$(korok path)" && git status
```

## Global Config (`~/.korok/config.toml`)

Built-in patterns are hardcoded in the tool:

```
AGENTS.md, CLAUDE.md, .claude/, .cursor/,
.github/copilot-instructions.md, .windsurfrules, .aider*
```

Users can override in config:

```toml
[patterns]
# Add extra patterns to discover
extra = [
  ".my-custom-agent-config",
  "ai-instructions.md",
]

# Exclude specific built-in patterns
exclude = [
  ".aider*",
]
```

## `.git/info/exclude` Management

Entries are managed between marker comments:

```gitignore
# ... existing user content ...

# korok:start
AGENTS.md
.cursor/
src/frontend/AGENTS.md
# korok:end
```

- Markers ensure idempotent updates
- Only korok-managed entries are touched

## Project Identification

1. Run `git remote -v` to get remotes
2. Extract repo name from remote URL (e.g., `git@github.com:org/client-foo.git` → `client-foo`)
3. Prefer remotes in order: `upstream` → `origin` → first available
4. Allow override with `korok link custom-name`

## Edge Cases

### Multiple machines

1. Clone/pull `~/.korok/` repo on new machine
2. Clone client project
3. Run `korok link` → detects repo name, creates symlinks to existing store files

### Repo name collision

Two different projects with same repo name:

- Use `korok link unique-name` to specify custom name

### Broken symlinks

- `korok status` detects and reports broken symlinks
- Happens when store file is deleted or store not cloned

### File conflicts on link

Interactive prompt with options:

1. Keep store version (discard local)
2. Keep local version (overwrite store)
3. Show diff (then choose)
4. Abort

## Implementation

**Language: Go**

- Single portable binary
- Fast compilation
- Simple to maintain

**Dependencies:**

- [cobra](https://github.com/spf13/cobra) - CLI framework
- [promptui](https://github.com/manifoldco/promptui) - Interactive prompts
- [BurntSushi/toml](https://github.com/BurntSushi/toml) - TOML parsing
- Git - shell out (requires git in PATH)

### Technical Decisions

**Project structure:**
```
korok/
├── main.go
├── cmd/                 # Cobra commands
├── internal/
│   ├── store/           # ~/.korok management, config parsing
│   ├── git/             # Shell out to git
│   ├── project/         # Detect name, discover files, manage .git/info/exclude
│   └── symlink/         # Symlink operations
```

**Directory handling:**
- Directories like `.cursor/` and `.claude/` are symlinked as a whole (not individual files)

**Config file:**
- Not created by default
- If `~/.korok/config.toml` exists, it's read; otherwise built-in defaults are used
- User creates manually when customization is needed

**Current project detection:**
- Walk up from cwd to find `.git/`
- Read remotes, prefer: upstream → origin → first available
- Extract repo name from URL

**Commit message auto-generation:**
- `korok commit` without `-m` generates message from changed projects
- Example: `"Update client-foo"` or `"Update client-foo, client-bar"`

**Error handling:**
- Return errors up the call stack
- Format user-facing messages at command level

**Testing:**
- Integration tests with real git in temp directories
