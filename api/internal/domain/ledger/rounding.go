package ledger

import (
	"cmp"
	"math/big"
	"slices"
)

// controlledMatrix applies the controlled rounding from docs/SPEC.md: it rounds
// rowTotals[r]*columnTotals[c]/total so every row sums to rowTotals[r] and every
// column sums to columnTotals[c]. Rows and columns keep the caller's order, and
// ties go to the lower row index and then the lower column index.
func controlledMatrix(rowTotals, columnTotals []int64) [][]int64 {
	rows := len(rowTotals)
	cols := len(columnTotals)
	total := new(big.Int)
	for _, amount := range rowTotals {
		total.Add(total, big.NewInt(amount))
	}
	type cell struct {
		row       int
		col       int
		remainder *big.Int
	}
	floors := make([][]int64, rows)
	chosen := make([][]bool, rows)
	rowNeed := make([]int64, rows)
	colNeed := make([]int64, cols)
	cells := make([]cell, 0, rows*cols)
	for row := 0; row < rows; row++ {
		floors[row] = make([]int64, cols)
		chosen[row] = make([]bool, cols)
		rowNeed[row] = rowTotals[row]
		for col := 0; col < cols; col++ {
			product := new(big.Int).Mul(big.NewInt(rowTotals[row]), big.NewInt(columnTotals[col]))
			quotient := new(big.Int)
			remainder := new(big.Int)
			quotient.QuoRem(product, total, remainder)
			floors[row][col] = quotient.Int64()
			rowNeed[row] -= quotient.Int64()
			cells = append(cells, cell{row: row, col: col, remainder: remainder})
		}
	}
	for col := 0; col < cols; col++ {
		colNeed[col] = columnTotals[col]
		for row := 0; row < rows; row++ {
			colNeed[col] -= floors[row][col]
		}
	}
	slices.SortFunc(cells, func(a, b cell) int {
		if c := b.remainder.Cmp(a.remainder); c != 0 {
			return c
		}
		if c := cmp.Compare(a.row, b.row); c != 0 {
			return c
		}
		return cmp.Compare(a.col, b.col)
	})
	for _, cell := range cells {
		if rowNeed[cell.row] == 0 || colNeed[cell.col] == 0 {
			continue
		}
		chosen[cell.row][cell.col] = true
		rowNeed[cell.row]--
		colNeed[cell.col]--
	}
	for {
		row := -1
		for candidate := 0; candidate < rows; candidate++ {
			if rowNeed[candidate] > 0 {
				row = candidate
				break
			}
		}
		if row == -1 {
			break
		}
		visitedRows := make([]bool, rows)
		visitedRows[row] = true
		if !augmentCells(row, chosen, rowNeed, colNeed, visitedRows, make([]bool, cols)) {
			break
		}
	}
	matrix := make([][]int64, rows)
	for row := 0; row < rows; row++ {
		matrix[row] = make([]int64, cols)
		for col := 0; col < cols; col++ {
			matrix[row][col] = floors[row][col]
			if chosen[row][col] {
				matrix[row][col]++
			}
		}
	}
	return matrix
}

func augmentCells(row int, chosen [][]bool, rowNeed, colNeed []int64, visitedRows, visitedCols []bool) bool {
	for col := 0; col < len(colNeed); col++ {
		if chosen[row][col] || visitedCols[col] {
			continue
		}
		visitedCols[col] = true
		if colNeed[col] > 0 {
			chosen[row][col] = true
			rowNeed[row]--
			colNeed[col]--
			return true
		}
		for other := 0; other < len(rowNeed); other++ {
			if !chosen[other][col] || visitedRows[other] {
				continue
			}
			visitedRows[other] = true
			if augmentCells(other, chosen, rowNeed, colNeed, visitedRows, visitedCols) {
				chosen[other][col] = false
				rowNeed[other]++
				chosen[row][col] = true
				rowNeed[row]--
				return true
			}
		}
	}
	return false
}
