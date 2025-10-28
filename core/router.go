package glim

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

type Router struct {
	root *node
}

func NewRouter() *Router {
	return &Router{root: &node{segment: "/"}}
}

func (r *Router) Search(method, path string) (h http.Handler, params map[string]string) {
	params = make(map[string]string)
	n := r.root.search(splitSegments(path), params)
	if n == nil {
		return nil, nil
	}
	e := n.endpoints[methodMap[method]]
	if e == nil {
		return nil, nil
	}
	h = e.handler

	return
}

func (r *Router) Insert(method, path string, h http.Handler) {
	var toks []token
	for _, seg := range splitSegments(path) {
		toks = append(toks, parseToken(seg))
	}
	r.root.insert(methodMap[method], toks, h)
}

type nodeType uint8

const (
	nodeLiteral nodeType = iota
	nodeRegexp
	nodeParam
	nodeWildcard
)

type methodType uint16

const (
	methodGet methodType = 1 << iota
	methodHead
	methodPost
	methodPut
	methodPatch
	methodDelete
	methodConnect
	methodOptions
	methodTrace
)

var methodMap = map[string]methodType{
	http.MethodGet:     methodGet,
	http.MethodHead:    methodHead,
	http.MethodPost:    methodPost,
	http.MethodPut:     methodPut,
	http.MethodPatch:   methodPatch,
	http.MethodDelete:  methodDelete,
	http.MethodConnect: methodConnect,
	http.MethodOptions: methodOptions,
	http.MethodTrace:   methodTrace,
}

type endpoint struct {
	handler http.Handler
}

type endpoints map[methodType]*endpoint

type node struct {
	segment string
	segs    []string

	typ    nodeType
	param  string
	regexp *regexp.Regexp

	children []*node

	endpoints endpoints
}

func (n *node) String() string {
	return n.render("", true, true)
}

func (n *node) search(segs []string, params map[string]string) *node {
	if len(segs) == 0 {
		return n
	}

	for _, c := range n.children {
		switch c.typ {
		case nodeLiteral:
			if ok, rest := c.matchLiteral(segs); ok {
				if hit := c.search(rest, params); hit != nil {
					return hit
				}
			}

		case nodeParam, nodeRegexp:
			seg := segs[0]
			if c.typ == nodeRegexp && !c.regexp.MatchString(seg) {
				continue
			}
			params[c.param] = seg
			if hit := c.search(segs[1:], params); hit != nil {
				return hit
			}

		case nodeWildcard:
			params["*"] = strings.Join(segs, "/")

			return c
		}
	}

	return nil
}

func (n *node) insert(method methodType, toks []token, h http.Handler) *node {
	// set handler for the leaf node
	if len(toks) == 0 {
		if n.endpoints == nil {
			n.endpoints = make(endpoints)
		}
		n.endpoints[method] = &endpoint{handler: h}

		return n
	}

	// find matching child to insert
	t := toks[0]
	for i, c := range n.children {
		if c.matchToken(t) {
			if c.typ == nodeLiteral {
				// find common segment
				k := 0
				for ; k < len(c.segs) && k < len(toks) && toks[k].typ == nodeLiteral && c.segs[k] == toks[k].raw; k++ {
				}
				if k < len(c.segs) {
					// split common segment
					inter := &node{
						segment:  strings.Join(c.segs[:k], "/"),
						segs:     c.segs[:k],
						children: []*node{c},
					}
					n.children[i] = inter
					c.segment = strings.Join(c.segs[k:], "/")
					c.segs = c.segs[k:]

					inter.insert(method, toks[k:], h)
				} else {
					c.insert(method, toks[k:], h)
				}
			} else {
				c.insert(method, toks[1:], h)
			}

			return n
		}
	}

	// construct new node
	c := &node{typ: t.typ, param: t.param}
	if t.typ == nodeRegexp {
		c.regexp = regexp.MustCompile(t.expr)
	}
	// merge continuous literal segments
	k := 0
	for ; k < len(toks) && toks[k].typ == nodeLiteral; k++ {
	}
	if k > 0 {
		c.segs = make([]string, k)
		for i := 0; i < k; i++ {
			c.segs[i] = toks[i].raw
		}
		c.segment = strings.Join(c.segs, "/")
		c.insert(method, toks[k:], h)
	} else {
		c.segment = t.raw
		c.insert(method, toks[1:], h)
	}

	// insert node by type priority
	index := 0
	for ; index < len(n.children); index++ {
		if n.children[index].typ > c.typ {
			break
		}
	}
	n.children = append(n.children, nil)
	copy(n.children[index+1:], n.children[index:])
	n.children[index] = c

	return n
}

func (n *node) matchLiteral(segs []string) (bool, []string) {
	if len(segs) < len(n.segs) {
		return false, nil
	}

	for i, s := range n.segs {
		if segs[i] != s {
			return false, nil
		}
	}

	return true, segs[len(n.segs):]
}

func (n *node) matchToken(t token) bool {
	if n.typ != t.typ {
		return false
	}

	switch t.typ {
	case nodeLiteral:
		return n.segs[0] == t.raw
	case nodeParam, nodeWildcard:
		return true
	case nodeRegexp:
		return n.param == t.param && n.regexp.String() == t.expr
	}

	return false
}

func (n *node) render(indent string, isRoot, isLast bool) string {
	var sb strings.Builder

	if !isRoot {
		sb.WriteString(indent)
		if isLast {
			sb.WriteString("└── ")
			indent += "    "
		} else {
			sb.WriteString("├── ")
			indent += "│   "
		}
	}

	sb.WriteString(n.segment)
	keys := make([]methodType, 0, len(n.endpoints))
	for t, e := range n.endpoints {
		if e.handler != nil {
			keys = append(keys, t)
		}
	}
	slices.Sort(keys)
	for _, t := range keys {
		switch t {
		case methodGet:
			sb.WriteString(" [" + http.MethodGet + "]")
		case methodHead:
			sb.WriteString(" [" + http.MethodHead + "]")
		case methodPost:
			sb.WriteString(" [" + http.MethodPost + "]")
		case methodPut:
			sb.WriteString(" [" + http.MethodPut + "]")
		case methodPatch:
			sb.WriteString(" [" + http.MethodPatch + "]")
		case methodDelete:
			sb.WriteString(" [" + http.MethodDelete + "]")
		case methodConnect:
			sb.WriteString(" [" + http.MethodConnect + "]")
		case methodOptions:
			sb.WriteString(" [" + http.MethodOptions + "]")
		case methodTrace:
			sb.WriteString(" [" + http.MethodTrace + "]")
		default:
			sb.WriteString(fmt.Sprintf(" [%v]", t))
		}
	}
	sb.WriteByte('\n')

	for i, c := range n.children {
		sb.WriteString(c.render(indent, false, i == len(n.children)-1))
	}

	return sb.String()
}

type token struct {
	typ              nodeType
	raw, param, expr string
}

func parseToken(seg string) (t token) {
	t.raw = seg

	switch {
	case seg == "*":
		t.typ = nodeWildcard

		return

	case strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}"):
		param, expr, hasExpr := strings.Cut(seg[1:len(seg)-1], ":")
		if param == "" {
			panic(fmt.Sprintf("parameter name cannot be empty in segment %q", seg))
		}
		t.param = param
		if hasExpr {
			t.typ = nodeRegexp

			if !strings.HasPrefix(expr, "^") {
				expr = "^" + expr
			}
			if !strings.HasSuffix(expr, "$") {
				expr = expr + "$"
			}
			t.expr = expr
		} else {
			t.typ = nodeParam
		}

		return

	default:
		t.typ = nodeLiteral

		return
	}
}

func splitSegments(s string) []string {
	return strings.FieldsFunc(s, func(c rune) bool { return c == '/' })
}
