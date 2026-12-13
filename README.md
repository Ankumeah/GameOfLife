# GameOfLife

![badass logo](logo.png)

My implimentation of the famous [Conway's Game of Life](https://en.wikipedia.org/wiki/Conway's_Game_of_Life)
written in [go](https://go.dev)

## How to build
> [!NOTE]
> [go](https://go.dev) is required

```sh
go build -ldflags='-s -w' -o gol .
```

## How to use
This is a [CLI](https://en.wikipedia.org/wiki/Command-line_interface)
app so you will need to use a [terminal](https://en.wikipedia.org/wiki/Terminal_emulator)
(oooo scary)

Just run this command below (replace gol with the name of the binary you compiled with / downloaded)

Side note: There is no reason I should have to specify all this other then the fact that sometimes
the people reviweing my work are not well versed with the terminal which is fine, no hate

```sh
./gol
```

## CLI options
> [!NOTE]
> You can also just do `./gol -h` or `./gol --help` to see this

```
Usage of ./gol:
  -a string
    	Char to use to represent an alive box. Must be of len 1 (default "*")
  -d string
    	Char to use to represent a dead box. Must be of len 1 (default ".")
  -t string
    	Amount of time before next tick. Use go's time.ParseDuartion format (default "0.5s")
```
