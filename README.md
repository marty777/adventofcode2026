# adventofcode2026
[Advent of Code 2026](https://adventofcode.com/2026) in Go

![Complete!](img/complete.png)

Hats off to [Eric Wastl](https://hachyderm.io/@ericwastl) for another excellent 12 days of puzzles! 

## Usage

```console
$ go run adventofcode2026 -day <DAY> -input <PATH>
```

or 

```console
$ go build adventofcode2026
$ adventofcode2026 -day <DAY> -input <PATH>
```

```console
Options:
   -day int
        Day solution to run (default 1)
  -input string
        Input source file path. Defaults to ./data/day[#]/input.txt
```

If no `-input` flag is passed, the default input file path of `./data/day[#]/input.txt` will be used for the given day.