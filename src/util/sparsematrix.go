package util

import (
	"fmt"
	"strings"
)

type SparseMatrix struct {
	Values DefaultDict[Vec2, float64]
	Dim    Vec2
}

func NewSparseMatrix(rows int, columns int) SparseMatrix {
	return SparseMatrix{Values: NewDefaultDict[Vec2](float64(0)), Dim: NewVec2(columns, rows)}
}

// Try a solution using Gaussian elimination and return the augmented entries in the row
// where the given variable_col has been isolated if possible
func (s *SparseMatrix) TrySolve(augmentedCols int, variable_col int) ([]float64, error) {
	pivot_rows := make(map[int]int) // Map of leading columns in pivot rows to row index
	var pos = NewVec2(0, 0)
	// For each row, zero previously found columns that correspond to pivot rows, and add
	// to the pivot rows by remaining leading column if any
	for r := range s.Dim.Y {
		pos.Y = r
		for c := range s.Dim.X - augmentedCols {
			pos.X = c
			if s.Values.ContainsKey(pos) {
				pivot_r, pivot := pivot_rows[c]
				if pivot {
					s.AddRowMul(r, pivot_r, -s.Values.Get(pos))
				}
			}
		}
		// if row is zeroed, continue
		var non_zeroes = 0
		var leading_col = -1
		for c := range s.Dim.X - augmentedCols {
			pos.X = c
			if s.Values.ContainsKey(pos) {
				if leading_col == -1 {
					leading_col = c
				}
				non_zeroes += 1
			}
		}
		if non_zeroes == 0 {
			continue
		}
		// Scale the row
		pos.X = leading_col
		scalar := 1 / s.Values.Get(pos)
		s.MulRow(r, scalar)
		// Subtract the leading column from any pivot rows where it is non-zero
		for _, pivot_r := range pivot_rows {
			pos.Y = pivot_r
			if s.Values.ContainsKey(pos) {
				s.AddRowMul(pivot_r, r, -s.Values.Get(pos))
			}
		}
		// Add this row to the pivots
		pivot_rows[leading_col] = r
	}

	variable_pivot_row, is_pivot := pivot_rows[variable_col]
	if !is_pivot {
		return nil, fmt.Errorf("Unable to find solution for variable column %d", variable_col)
	} else {
		augmented_entries := make([]float64, augmentedCols)
		for c := range augmentedCols {
			val, _ := s.Get(variable_pivot_row, s.Dim.X-augmentedCols+c)
			augmented_entries[c] = val
		}
		return augmented_entries, nil
	}
}

// Convert the matrix to row reduced eschelon form in place using Gauss-Jordan
// elimination if possible
func (s *SparseMatrix) RREF(augmentedCols int) error {
	// Remove any empty rows
	var pos = NewVec2(0, 0)
	for r := 0; r < s.Dim.Y; r++ {
		pos.Y = r
		var non_empty = 0
		for c := range s.Dim.X {
			pos.X = c
			if s.Values.ContainsKey(pos) {
				non_empty += 1
			}
		}
		if non_empty == 0 {
			s.DeleteRow(r)
			r -= 1
		}
	}
	// If the non-augmented matrix is not square
	if s.Dim.X != s.Dim.Y+augmentedCols {
		return fmt.Errorf("Non-augmented matrix is not square")
	}
	// If all equations have zeroes in a non-augmented column
	for c := range s.Dim.X - augmentedCols {
		pos.X = c
		var non_zeros = 0
		for r := range s.Dim.Y {
			pos.Y = r
			if s.Values.ContainsKey(pos) {
				non_zeros += 1
			}
		}
		if non_zeros == 0 {
			return fmt.Errorf("All entries in column %d are zero", c)
		}
	}
	// Row eschelon form
	for r := 0; r < s.Dim.Y; r++ {
		pos.Y = r
		pos.X = r
		// if this row has a zero in the triangular position, swap it for a lower row
		if !s.Values.ContainsKey(pos) {
			var swap_found = false
			for r2 := r + 1; r2 < s.Dim.Y; r2++ {
				pos.Y = r2
				if s.Values.ContainsKey(pos) {
					swap_found = true
					s.SwapRows(r, r2)
					break
				}
			}
			if !swap_found {
				return fmt.Errorf("Cannot find a row with a non-zero entry in column %d to swap for row %d", r, r)
			}
		}
		// zero the leading cells by addition/multiplication with higher rows
		pos.Y = r
		for c := 0; c < r; c++ {
			pos.X = c
			pos.Y = r
			if !s.Values.ContainsKey(pos) {
				continue
			}
			val := s.Values.Get(pos)
			pos.Y = c
			other_val := s.Values.Get(pos)
			scalar := -(val / other_val)
			s.AddRowMul(r, c, scalar)
		}
	}

	// Reduced row eschelon form
	for r := s.Dim.Y - 1; r >= 0; r-- {
		for c := s.Dim.X - augmentedCols - 1; c > r; c-- {
			pos.X = c
			pos.Y = r
			if !s.Values.ContainsKey(pos) {
				continue
			}
			val := s.Values.Get(pos)
			pos.Y = c
			other_val := s.Values.Get(pos)
			scalar := -(val / other_val)
			s.AddRowMul(r, c, scalar)
		}
	}
	// Scale each row
	for r := range s.Dim.Y {
		pos.X = r
		pos.Y = r
		val := s.Values.Get(pos)
		if val != 1 {
			scalar := 1 / val
			s.MulRow(r, scalar)
		}
	}
	return nil

}

func (s *SparseMatrix) Get(r, c int) (float64, bool) {
	if r < 0 || r >= s.Dim.Y || c < 0 || c >= s.Dim.X {
		return s.Values.DefaultVal, false
	}
	return s.Values.Get(NewVec2(c, r)), true
}

// Returns a list of the values in the given row
func (s *SparseMatrix) GetRow(r int) ([]float64, bool) {
	if r < 0 || r >= s.Dim.Y {
		return nil, false
	}
	row := make([]float64, s.Dim.X)
	pos := NewVec2(0, r)
	for i := range s.Dim.X {
		row[i] = s.Values.Get(pos)
		pos.X += 1
	}
	return row, true
}

// Returns a list of the values in the given column
func (s *SparseMatrix) GetCol(c int) ([]float64, bool) {
	if c < 0 || c >= s.Dim.X {
		return nil, false
	}
	col := make([]float64, s.Dim.Y)
	pos := NewVec2(c, 0)
	for i := range s.Dim.X {
		col[i] = s.Values.Get(pos)
		pos.Y += 1
	}
	return col, true
}

// Append a row to the bottom of the matrix
func (s *SparseMatrix) PushRow(row []float64) bool {
	if len(row) != s.Dim.X {
		return false
	}
	s.Dim.Y += 1
	var pos = NewVec2(0, s.Dim.Y-1)
	for i := range row {
		pos.X = i
		if row[i] == s.Values.DefaultVal {
			continue
		}
		s.Values.Insert(pos, row[i])
	}
	return true
}

// Remove the speciied row from the matrix if present
func (s *SparseMatrix) DeleteRow(r int) {
	if r < 0 || r >= s.Dim.Y {
		return
	}
	// Delete the row
	var pos = NewVec2(0, r)
	for range s.Dim.X {
		s.Values.Delete(pos)
		pos.X += 1
	}
	// Shift all lower values up by one row
	var temp_val float64
	var pos2 Vec2
	for row := r + 1; row < s.Dim.Y; row++ {
		pos.Y = row
		for col := range s.Dim.X {
			pos.X = col
			if s.Values.ContainsKey(pos) {
				temp_val = s.Values.Get(pos)
				pos2 = pos
				pos2.Y -= 1
				s.Values.Insert(pos2, temp_val)
				s.Values.Delete(pos)
			}
		}
	}
	s.Dim.Y -= 1
}

func (s *SparseMatrix) SwapRows(i, j int) bool {
	row_i, ok_i := s.GetRow(i)
	if !ok_i {
		return false
	}
	row_j, ok_j := s.GetRow(j)
	if !ok_j {
		return false
	}
	// Delete all values in both rows
	var pos = NewVec2(0, 0)
	for k := range s.Dim.X {
		pos.X = k
		pos.Y = i
		if s.Values.ContainsKey(pos) {
			s.Values.Delete(pos)
		}
		pos.Y = j
		if s.Values.ContainsKey(pos) {
			s.Values.Delete(pos)
		}
	}
	// Insert values into the swapped rows
	for k := range s.Dim.X {
		pos.X = k
		pos.Y = j
		if row_i[k] != s.Values.DefaultVal {
			s.Values.Insert(pos, row_i[k])
		}
		pos.Y = i
		if row_j[k] != s.Values.DefaultVal {
			s.Values.Insert(pos, row_j[k])
		}
	}
	return true
}

func (s *SparseMatrix) MulRow(r int, scalar float64) bool {
	if r < 0 || r >= s.Dim.Y {
		return false
	}
	var pos = NewVec2(0, r)
	for i := range s.Dim.X {
		pos.X = i
		if s.Values.ContainsKey(pos) {
			val := s.Values.Get(pos)
			s.Values.Insert(pos, val*scalar)
		}

	}
	return true
}

// Add row src multiplied by a scalar to row dst
func (s *SparseMatrix) AddRowMul(dst, src int, scalar float64) bool {
	if dst < 0 || dst >= s.Dim.Y || src < 0 || src >= s.Dim.Y {
		return false
	}
	src_row, _ := s.GetRow(src)
	var pos = NewVec2(0, dst)
	for i := range s.Dim.X {
		pos.X = i
		val := s.Values.Get(pos)
		val += src_row[i] * scalar
		if val == s.Values.DefaultVal {
			s.Values.Delete(pos)
		} else {
			s.Values.Insert(pos, val)
		}
	}
	return true
}

// Remove the speciied column from the matrix if present
func (s *SparseMatrix) DeleteCol(c int) {
	if c < 0 || c >= s.Dim.X {
		return
	}
	// Delete the row
	var pos = NewVec2(c, 0)
	for range s.Dim.Y {
		s.Values.Delete(pos)
		pos.Y += 1
	}
	// Shift all further right values left by one column
	var temp_val float64
	var pos2 Vec2
	for col := c + 1; col < s.Dim.X; col++ {
		pos.X = col
		for row := range s.Dim.Y {
			pos.Y = row
			if s.Values.ContainsKey(pos) {
				temp_val = s.Values.Get(pos)
				pos2 = pos
				pos2.X -= 1
				s.Values.Insert(pos2, temp_val)
				s.Values.Delete(pos)
			}
		}
	}
	s.Dim.X -= 1
}

func display_val(val float64, decimals int) string {
	format := fmt.Sprintf("%%.%df", decimals)
	return fmt.Sprintf(format, val)
}

func pad_string(str string, pad_to_width int) string {
	var result = str
	for len(result) < pad_to_width {
		result = " " + result
	}
	return result
}

func (s *SparseMatrix) String() string {
	var sb strings.Builder
	decimals := 2
	val_strings := make(map[Vec2]string)
	default_str := display_val(s.Values.DefaultVal, decimals)
	var max_width = len(default_str)
	for _, k := range s.Values.Keys() {

		str := display_val(s.Values.Get(k), decimals)
		if max_width < len(str) {
			max_width = len(str)
		}
		val_strings[k] = str
	}
	for r := range s.Dim.Y {
		for c := range s.Dim.X {
			pos := NewVec2(c, r)
			if s.Values.ContainsKey(pos) {
				sb.WriteString(pad_string(val_strings[pos], max_width+1))
			} else {
				sb.WriteString(pad_string(default_str, max_width+1))
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}
