# Gensis

A project templater written in go (written in one evening and sitting so expect breaking bugs)

## Quickstart

```bash
gensis --help

# List the templates found in ~/.config/gensis/templates
gensis list-templates

# Creates a project in the current dir with a provided template, defaults project name to example
gensis create rust

# Give the project a name
gensis create rust --name project_name
gensis create rust -n project_name

# Specific Output dir
gensis create rust --output ~/Coding/new_project
gensis create rust -o ~/Coding/new_project
```

## Templates

The directory structure of a template should look something like this

```
~/.config/gensis/templates/example
            ├── .envrc
            ├── devenv.nix
            ├── devenv.yaml
            ├── post-init
            └── pre-init
```

The files `post-init` and `pre-init` are scripts that run before or after (respectively) the files from the template has been copied over.
Files copied from the templates overwrite local ones.

The `post-init` and `pre-init` scripts should prefabbly start with these (optional)
```bash
#!/usr/bin/env bash
set -euo pipefail

# ...
```

In any of the files, except the scripts, you can use `{{PROJECT_NAME}}`, the cli will replace it with the given or default project name.

Scripts should use the `$PROJECT_NAME` env instead.
`$OUT_DIR` is also avaliale for scripts.

## Installing

#### Dependencies: 
 - go

```bash
git clone https://github.com/futurekismo-oss/gensis
cd gensis && go build
./gensis
```
use `go install` to install it globally. Make sure `$GOBIN` is in `$PATH`

### Nixos

```bash
nix run github:futurekismo-oss/gensis
# or
nix profile add github:futurekismo-oss/gensis
```
Try to do it the declarative way
