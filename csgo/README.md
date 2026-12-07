# CS:GO payload trial

This module reads 128-tick MR15 CS:GO demos with demoinfocs v4 and runs the
shared fragg engine over their facts. Run from this directory:

```sh
go run ./cmd/payload DEMO.dem OUT.json.gz
```

The command prints one JSON status line and writes the gzipped payload on
success. The production worker never imports this module.
