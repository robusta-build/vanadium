# Document access

Each file of `agents/` carries `## Document access` (`Owns:`, `Edits:`, `Reads:`) immediately followed by `## Resolve policy`. A project CLAUDE.md may redefine either section of an agent.

## Format

```md
## storyman §Resolve policy

<replaces the whole section of agents/storyman.md, for every agent that resolves a story>
```

- The heading may be of any level; its text is exactly `<agent> §Document access` or `<agent> §Resolve policy`, `<agent>` the file stem of `agents/<agent>.md`.
- Its body, up to the next heading of the same or a higher level, replaces that section whole. The other section stays the plugin's.
- `<genre>` is `story`, `epic`, `design doc`, `brainstorm`, `bulk` or `fix`. `Owns:` names at most one genre or `none`; `Edits:` is `none` or one sub-bullet per genre.

## Rules

- Valid: the redefinition replaces that section; the other section keeps the plugin text.
- `Document access` redefined holds for the agent it names, alone.
- `Resolve policy` redefined for the document owner of a genre binds every agent that resolves a document of that genre: `storyman §Resolve policy` binds epicman when it resolves a story, and replaces `story-rules.md` §Resolve for both.
- Ignored and reported: a heading naming an agent with no `agents/<agent>.md`, or whose title differs from the plugin's in case or wording (`storyman §resolve policy`, `storyman §Resolve rules`).
- Refused and reported, the plugin section staying: a redefinition with two `Owns:`, or an `Owns:` naming a genre another agent owns.
- Accepted: a second modification on a genre in `Edits:`; the project states it.
- The `Answer:` line of an Open Questions & Gaps entry is never listed in `Edits:`: `open-question` §Rules governs who fills it.

## Reporting

- The agent that reads the CLAUDE.md reports what it ignored or refused about its own sections.
- Boss, when it resolves, also reports the unknown agents and the near-miss titles.
- Nothing is written in a file.

## Resolve

The document owner of a genre is the agent whose `Owns:` names it. Boss hands the content to that owner, which applies its `## Resolve policy`. The answers of several stories of an epic go to epicman, which applies storyman's policy to them. A brainstorm and a bulk have no owner: a brainstorm content goes to storyman, never to bsman.
