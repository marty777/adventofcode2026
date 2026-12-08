package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"strings"
)

type day7RuleType int

const (
	day7At = iota
	day7From
	day7Between
)

type day7Rule struct {
	RuleType day7RuleType
	Coord    util.Vec2
	Node0    string
	Node1    string
	Node2    string
}

func (r day7Rule) Equal(other day7Rule) bool {
	if r.RuleType != other.RuleType {
		return false
	}
	switch r.RuleType {
	case day7At:
		return r.Node0 == other.Node0 && r.Coord == other.Coord
	case day7From:
		if r.Node0 == other.Node0 && r.Node1 == other.Node1 && r.Coord == other.Coord {
			return true
		} else if r.Node0 == other.Node1 && r.Node1 == other.Node0 && r.Coord == other.Coord.Neg() {
			return true
		}
	case day7Between:
		return r.Node0 == other.Node0 && ((r.Node1 == other.Node1 && r.Node2 == other.Node2) || (r.Node1 == other.Node2 && r.Node2 == other.Node1))
	}
	return false
}

func (r day7Rule) String() string {
	switch r.RuleType {
	case day7At:
		return fmt.Sprintf("%s is at %s", r.Node0, r.Coord)
	case day7From:
		return fmt.Sprintf("%s is %s from %s", r.Node0, r.Coord, r.Node1)
	case day7Between:
		return fmt.Sprintf("%s is between %s and %s", r.Node0, r.Node1, r.Node2)
	default:
		return "UNRECOGNIZED RULE TYPE"
	}
}

func day7_rule(line string, rules *[]day7Rule, rule_lookup *map[string][]int, aliases *util.DefaultDict[string, string]) {
	words := strings.Split(line, " ")
	node0 := words[0]
	var node1 = ""
	var node2 = ""
	ints := util.IntsFromString(line)
	var coord = util.NewVec2(0, 0)
	var ruleType = day7At
	if strings.Contains(line, "between") {
		ruleType = day7Between
		node1 = words[len(words)-3]
		node2 = words[len(words)-1]
		// coord = util.NewVec2(ints[0], ints[1])
	} else if strings.Contains(line, "from") {
		ruleType = day7From
		node1 = words[len(words)-1]
		coord = util.NewVec2(ints[0], ints[1])
	} else {
		coord = util.NewVec2(ints[0], ints[1])
	}
	if aliases != nil {
		if (*aliases).ContainsKey(node0) {
			node0 = (*aliases).Get(node0)
		}
		if (*aliases).ContainsKey(node1) {
			node1 = (*aliases).Get(node1)
		}
		if (*aliases).ContainsKey(node2) {
			node2 = (*aliases).Get(node2)
		}
	}

	rule := day7Rule{RuleType: day7RuleType(ruleType), Node0: node0, Node1: node1, Node2: node2, Coord: coord}
	var found = false
	for i := range *rules {
		if rule == (*rules)[i] {
			found = true
			break
		}
	}
	if !found {
		id := len(*rules)
		*rules = append(*rules, rule)
		if node0 != "" {
			_, contains := (*rule_lookup)[node0]
			if !contains {
				(*rule_lookup)[node0] = make([]int, 0)
			}
			(*rule_lookup)[node0] = append((*rule_lookup)[node0], id)
		}
		if node1 != "" {
			_, contains := (*rule_lookup)[node1]
			if !contains {
				(*rule_lookup)[node1] = make([]int, 0)
			}
			(*rule_lookup)[node1] = append((*rule_lookup)[node1], id)
		}
		if node2 != "" {
			_, contains := (*rule_lookup)[node2]
			if !contains {
				(*rule_lookup)[node2] = make([]int, 0)
			}
			(*rule_lookup)[node2] = append((*rule_lookup)[node2], id)
		}
	}
}

func day7_recurse(node string, rules *[]day7Rule, rule_lookup *map[string][]int, positions *map[string]util.Vec2, seen *util.Set[int]) (util.Vec2, bool) {
	val, contains := (*positions)[node]
	if contains {
		return val, true
	}
	node_rules, contains := (*rule_lookup)[node]
	if !contains {
		return util.NewVec2(0, 0), false
	}
	// fmt.Println("\tRecurse", node)
	for i := range node_rules {
		if (*seen).Contains(node_rules[i]) {
			continue
		}
		(*seen).Add(node_rules[i])
		// fmt.Println("\t\t", i, node_rules, (*rules)[node_rules[i]])

		rule := (*rules)[node_rules[i]]
		switch rule.RuleType {
		case day7At:
			(*positions)[node] = rule.Coord
			return (*positions)[node], true
		case day7From:
			if node == rule.Node0 {
				node1_pos, ok := day7_recurse(rule.Node1, rules, rule_lookup, positions, seen)
				if ok {
					(*positions)[node] = node1_pos.Add(rule.Coord)
					return (*positions)[node], true
				}
			} else if node == rule.Node1 {
				node0_pos, ok := day7_recurse(rule.Node0, rules, rule_lookup, positions, seen)
				if ok {
					(*positions)[node] = node0_pos.Sub(rule.Coord)
					return (*positions)[node], true
				}
			}
		case day7Between:
			if node == rule.Node0 {
				node1_pos, ok1 := day7_recurse(rule.Node1, rules, rule_lookup, positions, seen)
				node2_pos, ok2 := day7_recurse(rule.Node2, rules, rule_lookup, positions, seen)
				if ok1 && ok2 {
					diff := node2_pos.Sub(node1_pos)
					(*positions)[node] = node1_pos.Add(util.NewVec2(diff.X/2, diff.Y/2))
					return (*positions)[node], true
				}
			} else if node == rule.Node1 {
				node0_pos, ok0 := day7_recurse(rule.Node0, rules, rule_lookup, positions, seen)
				node2_pos, ok2 := day7_recurse(rule.Node2, rules, rule_lookup, positions, seen)
				if ok0 && ok2 {
					diff := node2_pos.Sub(node0_pos)
					(*positions)[node] = node2_pos.Sub(diff).Sub(diff)
					return (*positions)[node], true
				}
			} else if node == rule.Node2 {
				node0_pos, ok0 := day7_recurse(rule.Node0, rules, rule_lookup, positions, seen)
				node1_pos, ok1 := day7_recurse(rule.Node1, rules, rule_lookup, positions, seen)
				if ok0 && ok1 {
					diff := node1_pos.Sub(node0_pos)
					(*positions)[node] = node1_pos.Sub(diff).Sub(diff)
					return (*positions)[node], true
				}
			}
		}
	}
	return util.NewVec2(0, 0), false
}

func Day7(lines []string) {
	var part1 = ""
	rules := make([]day7Rule, 0)
	rule_lookup := make(map[string][]int)
	for i := range lines {
		day7_rule(lines[i], &rules, &rule_lookup, nil)
	}
	positions := make(map[string]util.Vec2)
	seen := util.NewSet[int]()
	part1_pos, _ := day7_recurse("SHOVEL", &rules, &rule_lookup, &positions, &seen)
	part1 = fmt.Sprintf("%d,%d", part1_pos.X, part1_pos.Y)

	fmt.Println("Part 1: ", part1)
}
