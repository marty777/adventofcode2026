package util

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Useful types - DefaultDict, Set, Vec2, Vec3

// Generic map struct with a default value returned if the key is not present
type DefaultDict[K comparable, V any] struct {
	Map        map[K]V
	DefaultVal V
}

// Construct a new DefaultDict with key type K, value type T and default
// value defaultVal
func NewDefaultDict[K comparable, V any](defaultVal V) DefaultDict[K, V] {
	return DefaultDict[K, V]{Map: make(map[K]V), DefaultVal: defaultVal}
}

// Insert or update a key,value pair in a DefaultDict
func (dict DefaultDict[K, V]) Insert(key K, value V) {
	dict.Map[key] = value
}

// Delete the given key from the DefaultDict
func (dict DefaultDict[K, V]) Delete(key K) {
	delete(dict.Map, key)
}

// Get a value from a DefaultDict corresponding to the key. If the key is
// not present in the map, return the DefaultVal.
func (dict DefaultDict[K, V]) Get(key K) V {
	if val, ok := dict.Map[key]; ok {
		return val
	} else {
		return dict.DefaultVal
	}
}

// Return the number of keys in the DefaultDict
func (dict DefaultDict[K, V]) Len() int {
	return len(dict.Map)
}

// Return the list of keys in the DefaultDict
func (dict DefaultDict[K, V]) Keys() []K {
	return slices.Collect(maps.Keys(dict.Map))
}

// Returns true if the given key exists in the DefaultDict
func (dict DefaultDict[K, V]) ContainsKey(key K) bool {
	_, ok := dict.Map[key]
	return ok
}

// Generic set struct
type Set[T comparable] struct {
	elements map[T]bool
}

// Construct a new empty Set with type T
func NewSet[T comparable]() Set[T] {
	return Set[T]{elements: make(map[T]bool)}
}

// Add an element to a Set
func (set Set[T]) Add(val T) {
	set.elements[val] = true
}

// Remove an element from a Set if present
func (set Set[T]) Remove(val T) {
	delete(set.elements, val)
}

// Return the number of elements in the Set
func (set Set[T]) Len() int {
	return len(set.elements)
}

// Return an array of the elements of the Set
func (set Set[T]) Elements() []T {
	var result = make([]T, 0)
	for k := range set.elements {
		result = append(result, k)
	}
	return result
}

// Returns true if the Set contains the given val
func (set Set[T]) Contains(val T) bool {
	_, contains := set.elements[val]
	return contains
}

// Return a Set with the union of the elements of this Set and other
func (set Set[T]) Union(other *Set[T]) Set[T] {
	result := NewSet[T]()
	for _, v := range set.Elements() {
		result.Add(v)
	}
	for _, v := range other.Elements() {
		result.Add(v)
	}
	return result
}

// Return a Set wth the intersection of the elements of this Set and other
func (set Set[T]) Intersection(other *Set[T]) Set[T] {
	result := NewSet[T]()
	for _, v := range set.Elements() {
		if other.Contains(v) {
			result.Add(v)
		}
	}
	return result
}

// Return the Set of all elements present in this Set but not in other
func (set Set[T]) Difference(other *Set[T]) Set[T] {
	result := NewSet[T]()
	for _, v := range set.Elements() {
		if !other.Contains(v) {
			result.Add(v)
		}
	}
	return result
}

// Return the Set of all elements in this Set or Other but not both
func (set Set[T]) SymmetricDifference(other *Set[T]) Set[T] {
	result := NewSet[T]()
	for _, v := range set.Elements() {
		if !other.Contains(v) {
			result.Add(v)
		}
	}
	for _, v := range other.Elements() {
		if !set.Contains(v) {
			result.Add(v)
		}
	}
	return result
}

// 2D integer vector struct
type Vec2 struct {
	X int
	Y int
}

// Return a new Vec2 with the given coordinates
func NewVec2(x int, y int) Vec2 {
	return Vec2{X: x, Y: y}
}

// Vector length in manhattan distance
func (v Vec2) Len() int {
	return Abs(v.X) + Abs(v.Y)
}

// String representation of a Vec2
func (v Vec2) String() string {
	return fmt.Sprintf("(%d, %d)", v.X, v.Y)
}

// Returns true if the coordinates of c are within a rectangle of dimensions
// (dim_x, dim_y) with an origin at (0,0)
func (v Vec2) InBounds(dim_x int, dim_y int) bool {
	return v.X >= 0 && v.X < dim_x && v.Y >= 0 && v.Y < dim_y
}

// Return the sum of this Vec2 and other
func (v Vec2) Add(other Vec2) Vec2 {
	return Vec2{X: v.X + other.X, Y: v.Y + other.Y}
}

// Return the difference of this Vec2 and other
func (v Vec2) Sub(other Vec2) Vec2 {
	return Vec2{X: v.X - other.X, Y: v.Y - other.Y}
}

// Return the negative of this Vec2
func (v Vec2) Neg() Vec2 {
	return Vec2{X: -v.X, Y: -v.Y}
}

// Return the multiple of this Vec2 and scalar
func (v Vec2) Mul(scalar int) Vec2 {
	return Vec2{X: v.X * scalar, Y: v.Y * scalar}
}

// Rotate the vector 90 degrees counter-clockwise
func (v Vec2) Rot() Vec2 {
	return Vec2{X: v.X*0 + v.Y*1, Y: v.X*-1 + v.Y*0}
}

// Reflect the vector across the Y axis
func (v Vec2) Reflect() Vec2 {
	return Vec2{X: v.X, Y: -v.Y}
}

// 3D integer vector struct
type Vec3 struct {
	X int
	Y int
	Z int
}

// Return a new Vec3 with the given coordinates
func NewVec3(x int, y int, z int) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

// String representation of a Vec3
func (v Vec3) String() string {
	return fmt.Sprintf("(%d, %d, %d)", v.X, v.Y, v.Z)
}

// Returns true if the coordinates of c are within a rectangular volume of
// dimensions (dim_x, dim_y, dim_z) with an origin at (0,0,0)
func (v Vec3) InBounds(dim_x int, dim_y int, dim_z int) bool {
	return v.X >= 0 && v.X < dim_x && v.Y >= 0 && v.Y < dim_y && v.Z >= 0 && v.Z < dim_z
}

// Return the sum of this Vec3 and other
func (v Vec3) Add(other Vec3) Vec3 {
	return Vec3{X: v.X + other.X, Y: v.Y + other.Y, Z: v.Z + other.Z}
}

// Return the multiple of this Vec3 and scalar
func (v Vec3) Mul(scalar int) Vec3 {
	return Vec3{X: v.X * scalar, Y: v.Y * scalar, Z: v.Z * scalar}
}

// General helper functions for reading inputs

// Read an input file and return a list of lines or an error
func ReadInput(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

// Group input lines into sections separated by blank lines
func Sections(lines *[]string) [][]string {
	sections := make([][]string, 1)
	for _, line := range *lines {
		if len(line) == 0 {
			sections = append(sections, make([]string, 0))
		} else {
			sections[len(sections)-1] = append(sections[len(sections)-1], line)
		}
	}
	return sections
}

// Return all decimal integers found in the given string
func IntsFromString(str string) []int {
	re := regexp.MustCompile(`-?\d+\.?\d*`)
	matches := re.FindAllString(str, -1)
	results := make([]int, 0)
	for _, match := range matches {
		num, err := strconv.Atoi(match)
		if err == nil {
			results = append(results, num)
		}
	}
	return results
}

// Return all decimal integers found in an array of strings.
// Preferable to calling IntsFromString repeatedly due to
// not needing to repeatedly re-compile the regex
func IntsFromStrings(strs *[]string) [][]int {
	re := regexp.MustCompile(`-?\d+\.?\d*`)
	results := make([][]int, len(*strs))
	for i, str := range *strs {
		matches := re.FindAllString(str, -1)
		for _, match := range matches {
			num, err := strconv.Atoi(match)
			if err == nil {
				results[i] = append(results[i], num)
			}
		}

	}
	return results
}

// Return all decimal floats found in the given string
func FloatsFromString(str string) []float64 {
	re := regexp.MustCompile(`[+-]?([0-9]*[.])?[0-9]+`)
	matches := re.FindAllString(str, -1)
	results := make([]float64, 0)
	for _, match := range matches {
		num, err := strconv.ParseFloat(match, 64)
		if err == nil {
			results = append(results, num)
		}
	}
	return results
}

// Return all decimal floats found in an array of strings.
// Preferable to calling FloatsFromString repeatedly due to
// not needing to repeatedly re-compile the regex
func FloatsFromStrings(strs *[]string) [][]float64 {
	re := regexp.MustCompile(`[+-]?([0-9]*[.])?[0-9]+`)
	results := make([][]float64, len(*strs))
	for i, str := range *strs {
		matches := re.FindAllString(str, -1)
		for _, match := range matches {
			num, err := strconv.ParseFloat(match, 64)
			if err == nil {
				results[i] = append(results[i], num)
			}
		}
	}
	return results
}

// 2D grid input functions

// Read a grid into a 2D array of single character strings
func ReadGrid(lines *[]string) [][]string {
	grid := make([][]string, len(*lines))
	for i, line := range *lines {
		grid[i] = strings.Split(line, "")
	}
	return grid
}

// Print a 2D array of strings to stdout
func PrintGrid(grid *[][]string) {
	for y := 0; y < len(*grid); y++ {
		for x := 0; x < len((*grid)[y]); x++ {
			fmt.Print((*grid)[y][x])
		}
		fmt.Println()
	}
}

// Read a grid into a DefaultDict and return the DefaultDict and the grid width and height, or an error
func ReadGridDict(lines *[]string, defaultVal string) (DefaultDict[Vec2, string], int, int, error) {
	dict := NewDefaultDict[Vec2, string](defaultVal)
	if len(*lines) == 0 {
		return dict, 0, 0, fmt.Errorf("lines are empty")
	}
	height := len(*lines)
	width := len((*lines)[0])
	grid := ReadGrid(lines)
	for y := range grid {
		if len(grid[y]) != width {
			return dict, 0, 0, fmt.Errorf("Irregular grid: expecting width %d at line %d, found %d", width, y, len(grid[y]))
		}
		for x := 0; x < len(grid[y]); x++ {
			if grid[y][x] != defaultVal {
				dict.Insert(NewVec2(x, y), grid[y][x])
			}
		}
	}
	return dict, width, height, nil
}

// Print a grid represented by a DefaultDict to stdout
func PrintGridDict(gridDict *DefaultDict[Vec2, string], width int, height int) {
	for y := range height {
		for x := range width {
			vec := NewVec2(x, y)
			fmt.Print((*gridDict).Get(vec))
		}
		fmt.Println()
	}
}

// Directional helpers

// Delta vectors to orthogonally adjacent coords N,E,S,W
func Adjacent4() [4]Vec2 {
	return [4]Vec2{NewVec2(0, -1), NewVec2(1, 0), NewVec2(0, 1), NewVec2(-1, 0)}
}

// Delta vectors to orthogonally adjacent coords N,E,S,W + self
func Adjacent5() [5]Vec2 {
	return [5]Vec2{NewVec2(0, -1), NewVec2(1, 0), NewVec2(0, 1), NewVec2(-1, 0), NewVec2(0, 0)}
}

// Delta vectors to adjacent coords including diagonals N,NE,E,SE,S,SW,W,NW
func Adjacent8() [8]Vec2 {
	return [8]Vec2{NewVec2(0, -1), NewVec2(1, -1), NewVec2(1, 0), NewVec2(1, 1), NewVec2(0, 1), NewVec2(-1, 1), NewVec2(-1, 0), NewVec2(-1, -1)}
}

// Delta vectors to adjacent coords including diagonals
// N,NE,E,SE,S,SW,W,NW + self
func Adjacent9() [9]Vec2 {
	return [9]Vec2{NewVec2(0, -1), NewVec2(1, -1), NewVec2(1, 0), NewVec2(1, 1), NewVec2(0, 1), NewVec2(-1, 1), NewVec2(-1, 0), NewVec2(-1, -1), NewVec2(0, 0)}
}

// Return map of directional characters ^>v< to direction deltas
func ArrowDirs() map[string]Vec2 {
	return map[string]Vec2{"^": NewVec2(0, -1), ">": NewVec2(1, 0), "v": NewVec2(0, 1), "<": NewVec2(-1, 0)}
}

// Math functions

// Return the positive residue of x modulo m
func AbsMod(x int, m int) int {
	return ((x % m) + m) % m
}

// Returns the absolute value of an integer
func Abs(val int) int {
	if val < 0 {
		return -val
	}
	return val
}

// Returns a list of primes less than limit
func Eratosthenes(limit int) []int {
	local_limit := limit
	if local_limit < 2 {
		local_limit = 2
	}
	primes := make([]int, 0)
	sieve := make([]bool, local_limit)
	increment := 2
	for {
		for i := 2 * increment; i < local_limit; i += increment {
			sieve[i] = true
		}
		done := true
		for i := increment + 1; i < local_limit; i++ {
			if !sieve[i] {
				increment = i
				done = false
				break
			}
		}
		if done {
			break
		}
	}
	for i := 2; i < local_limit; i++ {
		if !sieve[i] {
			primes = append(primes, i)
		}
	}
	return primes
}

// Return the digits of x in base n read left to right, optionally padded
// to required_len (ignored if zero)
func NumToDigits(x int, n int, required_len int) []int {
	digits := make([]int, 0)
	x_temp := x
	for x_temp > 0 {
		digit := x_temp % n
		digits = slices.Insert(digits, 0, digit)
		x_temp -= digit
		x_temp /= n
	}
	// If x == 0
	if len(digits) == 0 {
		digits = append(digits, 0)
	}
	for required_len > len(digits) {
		// prepend with zeros
		digits = slices.Insert(digits, 0, 0)
	}
	return digits
}

// Given a sequence of digits in base n, compose the represented integer
func DigitsToNum(digits *[]int, n int) int {
	x := 0
	for i := range slices.Backward(*digits) {
		power := int(math.Pow(float64(n), float64(len(*digits)-1-i)))
		x += (*digits)[i] * power
	}
	return x
}

// Compute the GCD of a and b
func GCD(a int, b int) int {
	if a == b {
		return a
	}
	if b == 0 || a == 0 || b == 1 || a == 1 {
		return 1
	}
	g, _, _ := ExtendedGCD(a, b)
	return g
}

// Compute the common GCD between a list of integers
func GCDList(vals *[]int) int {
	if len(*vals) < 1 {
		return 1
	}
	if len(*vals) < 2 {
		return (*vals)[0]
	}
	result := GCD((*vals)[0], (*vals)[1])
	for i := 2; i < len(*vals); i++ {
		result = GCD(result, (*vals)[i])
	}
	return result
}

// Compute  (GCD(a,b), x, y) such that ax + by = GCD(a,b)
// via the extended Euclidean algorithm
func ExtendedGCD(a int, b int) (int, int, int) {
	if a == 0 {
		return b, 0, 1
	} else {
		gcd, x, y := ExtendedGCD(b%a, a)
		return gcd, y - (b/a)*x, x
	}
}

// Construct x^n % m for non-negative n
func ModExp(x int, n uint, m int) int {
	if n == 0 {
		return 1
	}
	result := 1
	for {
		if n == 1 {
			return (result * x) % m
		}
		if n%2 == 0 {
			// if n even, square x, halve n
			x = (x * x) % m
			n /= 2
		} else {
			// if n odd, mult result by x, decrement n
			result = (result * x) % m
			n -= 1
		}
	}
}

// Compute the modular multiplicative inverse of x modulo p if p >= 1
// and x,p coprime if possible
func ModInv(x int, p int) (int, bool) {
	if p < 1 {
		return 0, false
	}
	gcd, i, _ := ExtendedGCD(x, p)
	if gcd != 1 {
		return 0, false
	}
	return (i%p + p) % p, true
}

// Compute the least common multiple of a,b
func LCM(a int, b int) int {
	ab_product_abs := a * b
	if ab_product_abs < 0 {
		ab_product_abs *= -1
	}
	return ab_product_abs / GCD(a, b)
}

// Calculate a remainder satisfying all given congruences (having pairwise
// coprime moduli) using the Chinese Remainder Theorem. Congruences are passed
// as pairs of [modulus, remainder]
func CRT(congruences *[][]int) (int, bool) {
	// require all moduli to be pairwise coprime
	for i := 0; i < len(*congruences); i++ {
		for j := i + 1; j < len(*congruences); j++ {
			if GCD((*congruences)[i][0], (*congruences)[j][0]) != 1 {
				return 0, false
			}
		}
	}
	sum := 0
	product := 1
	for i := 0; i < len(*congruences); i++ {
		product *= (*congruences)[i][0]
	}
	for i := 0; i < len(*congruences); i++ {
		m := product / (*congruences)[i][0]
		inverse, ok := ModInv(m, (*congruences)[i][0])
		if !ok {
			return 0, false
		}
		sum += (*congruences)[i][1] * inverse * m
	}
	return sum % product, true
}
