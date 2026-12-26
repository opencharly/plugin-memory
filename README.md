# plugin-memory

The capability type `memory`: memory that a node is given.

## What it provides

- `type:memory` — an entry of `need:` or `use:` that names how much memory a deployment gets.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  memory: '@github.com/opencharly/plugin-memory:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-memory/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names it:

```yaml
browser:
  description: Runs a browser with many pages.
  need:
    memory:
      ram: {size: 8G}
      shm: {size: 1G}
```

- `ram` is the memory the deployment gets at most. `shm` is the size of `/dev/shm`, which its processes share.
- Under `need:`, the deployment does not start on a host that cannot give it. Under `use:`, it then starts without the limit.
- Deployments share the memory of the host. With `ram: {size: 8G, exclusive: true}`, one deployment has it alone while it runs.
- The memory of a graphics card belongs to the type `gpu`.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-memory/plugin-memory/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
