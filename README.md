Advent Of Code 2026
===================

How I spent my fourth and **again last** :rofl: time solving [Advent Of Code](https://adventofcode.com/) for 2026.

Solutions
---------

| Problem                                                     | Solution                            |
|:------------------------------------------------------------|:------------------------------------|
| [Dusty Shed](https://adventofcode.com/2026/day/1)           | [day01.go](./internal/aoc/day01.go) |
| [Fulminating Farmland](https://adventofcode.com/2026/day/2) | [day02.go](./internal/aoc/day02.go) |
| [Foggy Forest](https://adventofcode.com/2026/day/3)         | [day03.go](./internal/aoc/day03.go) |
| [Perilous Pier](https://adventofcode.com/2026/day/4)        | [day04.go](./internal/aoc/day04.go) |
| [Rhythmic Factory](https://adventofcode.com/2026/day/5)     | [day05.go](./internal/aoc/day05.go) |

System Requirements
-------------------

```shell
> go version
# go version go1.27.3

just --version
# just 1.59.0
```

Development
-----------

```shell
# install dependencies
go mod tidy

# check code integrity
just install code test

# setup safe development (optional)
git config --local core.hooksPath .githooks
```

Testing
-------

```shell
# run quick checks
just test smoke # or just test

# run with coverage
just test cover
```
