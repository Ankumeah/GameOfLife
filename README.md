# GameOfLife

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

Just run this command below (replace gol with teh name of the binary you compiled with / downloaded)

Side note: There is no reason I should have to specify all this other then the fact that sometimes
the people reviweing my work are not well versed with the terminal which is fine, no hate

```sh
./gol
```
