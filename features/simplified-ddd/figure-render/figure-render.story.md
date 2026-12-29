---
feature: figure-render
infix: FIGURE_RENDER
status: ACTIVE
---

# Story : LikeC4 figures rendered as images, the source kept at the end

## Story

As Nicolas, I want `vanadium likec4 render <document.md>` to turn the LikeC4 blocks of a Markdown document into images shown where the blocks were, the LikeC4 source moved to the end of the document, so that I read a drawing instead of LikeC4 code in my documents.

## Context & goal

The Boundaries sections of epics, stories and designs open with a LikeC4 block (skill `boundaries`), read today as source. The rendered image is what the reader sees; the source stays at the end of the document, as a reference, and remains what an agent edits.

The command belongs to the Go executable and calls the LikeC4 CLI, which runs on Node. Rendering is optional: on a machine without Node the document keeps its LikeC4 source and gets no image. Layout and size are tuned by trials on real documents of this repository. The `likec4-image` line of the epic: renamed `figure-render`, a slug carries no digit.

## Acceptance Criteria

- AC-FIGURE_RENDER-1 : Given a document with two LikeC4 blocks and Node on the machine, When Nicolas runs `vanadium likec4 render <document.md>`, Then two image files are written next to the document, each block is replaced in place by a link to its image, the two sources sit at the end of the document, and the exit code is 0
- AC-FIGURE_RENDER-2 : Given a document already rendered, its source edited at the end, When the command runs again, Then the image is rewritten from the edited source, and the document holds one link and one source per figure, no duplicate
- AC-FIGURE_RENDER-3 : Given a machine without Node, When the command runs, Then the document is left byte for byte, no image is written, a stderr line says rendering needs Node, and the exit code is 0
- AC-FIGURE_RENDER-4 : Given a block LikeC4 rejects, When the command runs, Then the exit code is 3, stderr names the block, and the document is left byte for byte
- AC-FIGURE_RENDER-5 : Given the skill `boundaries`, When an agent writes or edits a figure in a rendered document, Then it edits the source at the end and leaves the image link at the top of the section
- AC-FIGURE_RENDER-6 : Given the Boundaries figures of this epic and of two other documents of this repository, When they are rendered, Then Nicolas reads each image in the IntelliJ Markdown preview without zooming, and the settings that achieve it are those of the command
- AC-FIGURE_RENDER-7 : Given the business edge cases, When they are replayed, Then a document with no LikeC4 block is left byte for byte, exit 0 ; Node present but the LikeC4 CLI unreachable (no network) behaves as without Node ; a LikeC4 block inside another fenced block is not rendered ; a wrong argument or a missing file exits 1 with a usage line

## Boundaries

Zoom: apps and modules.

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
  }
  go = module {
    #modified
  }
  user = external 'Nicolas at a CLI'
  likec4 = external 'LikeC4 CLI'
  vanadium -> go 'CLI'
  user -> go 'CLI'
  go -> likec4 'CLI'
}
```

- CLI API of module `go` — modified: new command

```
vanadium likec4 render <document.md>   0 images written, or none without Node | 1 usage | 3 a block LikeC4 rejects
stdout: one line per image written
```

- CLI API of app `vanadium` — modified: the skill `boundaries` places the image link first in the section and the LikeC4 source at the end of the document; the agent that renders follows OQ-FIGURE_RENDER-1

## Open Questions & Gaps

- OQ-FIGURE_RENDER-1: Who runs the rendering: Nicolas by hand when he wants images, or every agent that writes a LikeC4 figure, right after writing it?
- Proposition: the agents that write a figure (epicman, storyman, designman) run it after writing, when Node is present; Nicolas can also run it by hand. Without Node nothing changes and they say so in one line.
- Rationale: an image nobody renders is never seen; the run is optional and leaves the source intact, so automating it costs nothing on a machine without Node.
- Rloq: true
- Answer:

- OQ-FIGURE_RENDER-2: Which image format: SVG, sharp at any zoom but not shown by every Markdown viewer, or PNG, shown everywhere but blurred when enlarged?
- Proposition: PNG, committed next to the document.
- Rationale: the IntelliJ preview and the Git hosting both show PNG; a figure is read at its width, rarely enlarged.
- Rloq: true
- Answer:

## Documentation updates

- create the command `vanadium likec4 render` in the CLI reference of `docs/` — why: new command, its exit codes and the Node requirement
