# Coding agents

The repository has a skill in the open [Agent Skills](https://agentskills.io) format. With it an agent such as Codex, Cursor or Claude Code

- installs cci-lint if it is missing;
- sets it up in your project: config, compiler flags, a `lint` target in the build, hooks and CI;
- explains what it did and how to use it;
- lints its own changes to C and C++ code, and fixes what it finds;
- upgrades cci-lint, its tools and the skill itself when you ask.

## Add the skill

### Any agent

With [skills](https://github.com/vercel-labs/skills), which needs Node.js. Run it in your project:

```sh
npx skills add HardDie/cci-lint
```

It asks which agents you use. `-g` installs for all your projects.

### By hand

A skill is a directory with text files. Copy it to `.agents/skills`, where Codex, Cursor and many others look:

```sh
dir=.agents/skills
mkdir -p "$dir"
curl -sSfL https://github.com/HardDie/cci-lint/archive/refs/heads/main.tar.gz |
  tar -xz -C "$dir" --strip-components=2 cci-lint-main/skills/cci-lint
```

Claude Code looks in `.claude/skills`. Link the same copy there:

```sh
mkdir -p .claude/skills
ln -s ../../.agents/skills/cci-lint .claude/skills/cci-lint
```

Commit the result, and everyone who works on the project has the skill.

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

## Use it

Ask the agent in your own words:

```text
Set up cci-lint in this project and add it to the build.
```

The setup also adds a few lines to `AGENTS.md` or `CLAUDE.md`, so that agents use cci-lint in every later session, also those without the skill.

## Upgrade

Ask the agent:

```text
Upgrade cci-lint and its skill.
```

It runs a script of the skill, which you can also run yourself in the project:

```sh
sh .agents/skills/cci-lint/scripts/upgrade.sh        # everything
sh .agents/skills/cci-lint/scripts/upgrade.sh skill  # only the skill
sh .agents/skills/cci-lint/scripts/upgrade.sh tools  # only cci-lint and its tools
```

- The skill comes from the `main` branch. If the script replaces the directory itself, it keeps the old copy and prints where.
- cci-lint becomes the latest release, in the place where it is now. The release pins the versions of clang-tidy, cppcheck and others; the script downloads them.
- What `npx skills`, Claude Code, Homebrew or Scoop installed is upgraded with that manager.
- Versions that your CI or `.cci-lint.yml` pins do not change.

A skill without `scripts/upgrade.sh` is older than this command. Add it again as above, once.
