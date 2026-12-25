# Coding agents

The repository has a skill in the open [Agent Skills](https://agentskills.io) format. With it an agent such as Claude Code, Codex or Cursor

- installs cci-lint if it is missing;
- sets it up in your project: config, compiler flags, a `lint` target in the build, hooks and CI;
- explains what it did and how to use it;
- lints its own changes to C and C++ code, and fixes what it finds.

## Add the skill

### Any agent

With [skills](https://github.com/vercel-labs/skills), which needs Node.js. Run it in your project:

```sh
npx skills add HardDie/cci-lint
```

It asks which agents you use. `-g` installs for all your projects.

### Claude Code

As a plugin, which `claude plugin update cci-lint@cci-lint` keeps current:

```sh
claude plugin marketplace add HardDie/cci-lint
claude plugin install cci-lint@cci-lint
```

To offer it to everyone who works on a project, commit this `.claude/settings.json`:

```json
{
  "extraKnownMarketplaces": {
    "cci-lint": { "source": { "source": "github", "repo": "HardDie/cci-lint" } }
  },
  "enabledPlugins": { "cci-lint@cci-lint": true }
}
```

### By hand

A skill is a directory with text files. Copy it to where your agent looks: `.claude/skills` for Claude Code, `.agents/skills` for Codex, Cursor and others.

```sh
dir=.claude/skills
mkdir -p "$dir"
curl -sSfL https://github.com/HardDie/cci-lint/archive/refs/heads/main.tar.gz |
  tar -xz -C "$dir" --strip-components=2 cci-lint-main/skills/cci-lint
```

Commit the directory, and everyone who works on the project has the skill.

## Use it

Ask the agent in your own words:

```text
Set up cci-lint in this project and add it to the build.
```

The setup also adds a few lines to `AGENTS.md` or `CLAUDE.md`, so that agents use cci-lint in every later session, also those without the skill.
