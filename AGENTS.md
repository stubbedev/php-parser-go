# Agent instructions

## What this repo is

A library for reading and understanding PHP without running it. It is consumed
only as a Go library (the Tusk language server is the main consumer); there is
no standalone CLI and none is to be added.

## Direction

The repo grows a semantic layer on top of the parser, equivalent to what mago's
codex and analyzer provide, with PHPStan/Psalm semantics as the reference rather
than mago specifically:

- `types`: the type model (atomic types, unions, subtyping, template
  substitution, expansion).
- `codex`: per-file metadata of classes, functions and constants with native and
  doc types, and a codebase that populates inheritance, templates and members
  across files.
- an analyzer on top of the codex, after the codex is complete.

The codex comes first and is finished before analyzer work starts.

## Performance

The library is optimized to provide everything it does at the lowest cost in
memory, allocations and syscalls. New code holds to the same standard:

- Store data flat, in packed records with interned text and 32-bit IDs, the way
  `ast`, `symbols.Table` and `phpdoc.Doc` do; no pointer-rich heap graphs the
  garbage collector has to scan.
- Reuse buffers and pooled workspaces; no allocation per node, type or member on
  hot paths.
- Compute derived data lazily and on demand instead of precomputing it for every
  declaration.

## Literals

Never repeat a rune or string literal. Punctuation and PHP words come from the
constants of the package that owns them, and every package uses those:

- `token.Char*` for characters and `token.Text*` for PHP text, including the
  native type and class-reference words (`token.TextSelf`, `token.TextInt`, ...).
- `phpdoc` for the doc-type keywords.

When a needed constant does not exist, add it to the owning package and use it
everywhere, replacing any existing copies.

## Development

Tools come from the Nix flake: run commands through `nix develop --command ...`
(or `direnv allow`). `just check` runs vet, lint, test and build.
