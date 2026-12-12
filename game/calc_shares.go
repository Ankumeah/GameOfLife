package game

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
