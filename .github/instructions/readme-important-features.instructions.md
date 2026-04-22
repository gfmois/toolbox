---
description: "Use when implementing, changing, or removing important features in toolbox-cli. Ensure README workflow and command guidance are updated in the same change."
name: "README Updates For Important Features"
applyTo: "**"
---
# README Update Rule

When you modify an important feature of this codebase, update README.md in the same task.

Treat a change as an important feature when it affects at least one of these:
- User-visible CLI behavior, command names, help text, flags, prompts, or output.
- Core plugin workflows (add, discover, list, remove, exec).
- Release, packaging, installation, or distribution behavior.
- Required configuration, secrets, environment variables, or setup steps.

Required actions:
- Update the relevant README sections to reflect the new behavior.
- Add or revise usage examples when command behavior changes.
- Keep README terminology aligned with CLI output.
- If no README update is needed, explicitly state why in the final response.
