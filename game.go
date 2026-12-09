package main

type Game struct {
	Map [][]*Cell
}

type Cell struct {
	Alive  int
	Shares int
}

func (c *Cell) Update() {
	if c.Shares == 3 {
		c.Alive = 1
	} else if c.Alive != 1 || c.Shares != 2 {
		c.Alive = -1
	}
}

func (g *Game) Update() {
	oldState := deepCopyMap(g.Map)

	for _, row := range g.Map {
		for _, col := range row {
			col.Update()
		}
	}

	g.CalcShares(oldState)
}

func (g *Game) CalcShares(oldState [][]*Cell) {
	for r, row := range g.Map {
		for c, col := range row {
			shares := 0

			if r != 0 {
				if g.Map[r-1][c].Alive == 1 {
					shares++
				}
				if c != 0 && g.Map[r-1][c-1].Alive == 1 {
					shares++
				}
				if c != len(g.Map[r-1])-1 && g.Map[r-1][c+1].Alive == 1 {
					shares++
				}
			}
			if r != len(g.Map)-1 {
				if g.Map[r+1][c].Alive == 1 {
					shares++
				}
				if c != 0 && g.Map[r+1][c-1].Alive == 1 {
					shares++
				}
				if c != len(g.Map[r+1])-1 && g.Map[r+1][c+1].Alive == 1 {
					shares++
				}
			}
			if c != 0 && g.Map[r][c-1].Alive == 1 {
				shares++
			}
			if c != len(g.Map[r])-1 && g.Map[r][c+1].Alive == 1 {
				shares++
			}

			col.Shares = shares
		}
	}
}

func deepCopyMap(src [][]*Cell) [][]*Cell {
	dst := make([][]*Cell, len(src))

	for i, srcRow := range src {
		dst[i] = append([]*Cell(nil), srcRow...)
	}

	return dst
}
