---
name: starter-skill-authoring
description: "Use when writing or updating an Agent Skill for the starter or a generated application. Ensures the skill follows the Agent Skills spec, cites real files/APIs, stays small and is discoverable."
---

# Author a skill

## Shape

- One directory per skill under `.agents/skills/<name>/` with a `SKILL.md`.
- Frontmatter: `name` and a `description` that says when to use it, in one sentence.
- A short body with concrete paths, commands and pitfalls. Put long references in `references/`.
- Progressive disclosure: the `SKILL.md` is the index; details load only when needed.

## Accuracy

- Every path exists. Every command was run.
- Every API is the installed version. Point at the file or the official doc.
- Do not duplicate official Laravel skills; link to them.
- Do not describe a capability that the generated `starter.json` does not list.
- Include the test or observation that proves the skill's workflow.

## Placement

- Starter maintenance skills live in `.agents/skills` and are not copied to generated apps.
- Generated-app skills live in `templates/<backend>/studio/.agents/skills`.
- The generated `AGENTS.md` names the skills that apply to that configuration.

## Review

- Read the skill cold as an agent with no context.
- Remove anything that is not actionable.
- Run the commands it recommends in a temporary generated app.
