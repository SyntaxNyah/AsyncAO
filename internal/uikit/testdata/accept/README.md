# Acceptance cases: template expansion, bindings and actions

Data for `docs/UI_MARKUP_PLAN.md` phases 1 and 2 (template expansion, binding names, `if=`,
actions); the runner comes with the first of them. File layout: `internal/theme/testdata/accept/README.md`.
Every case is a theme folder (`layout.html` plus its files) loaded, expanded and bound; only
`-- problems --` is checked.

## Test bindings

The runner registers exactly these, and nothing else:

| Name | Kind |
|---|---|
| `server.name` | text |
| `server.can_flip` | bool |
| `ic.message` | text, two-way |
| `ic.locked` | bool |
| `ic.send` | action, 0 parameters |
| `ic.shout` | action, 1 parameter |
| `charselect.characters` | list with fields `id`, `name`, `icon`, `taken` |
| `charselect.pick` | action, 1 parameter |
