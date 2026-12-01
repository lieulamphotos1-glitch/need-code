package wordsearchii

type wsNode struct {
	children [26]*wsNode
	childCnt int
	word     string
}

func findWords(board [][]byte, words []string) []string {
	rows := len(board)
	if rows == 0 || len(board[0]) == 0 || len(words) == 0 {
		return []string{}
	}
	cols := len(board[0])

	root := &wsNode{}
	for _, w := range words {
		if len(w) == 0 {
			continue
		}
		cur := root
		for i := 0; i < len(w); i++ {
			idx := w[i] - 'a'
			if cur.children[idx] == nil {
				cur.children[idx] = &wsNode{}
				cur.childCnt++
			}
			cur = cur.children[idx]
		}
		cur.word = w
	}

	res := make([]string, 0)
	var dfs func(r, c int, parent *wsNode)
	dfs = func(r, c int, parent *wsNode) {
		ch := board[r][c]
		idx := ch - 'a'
		node := parent.children[idx]
		if node == nil {
			return
		}
		if node.word != "" {
			res = append(res, node.word)
			node.word = ""
		}
		if node.childCnt > 0 {
			board[r][c] = '#'
			if r > 0 && board[r-1][c] != '#' && node.childCnt > 0 {
				dfs(r-1, c, node)
			}
			if r+1 < rows && board[r+1][c] != '#' && node.childCnt > 0 {
				dfs(r+1, c, node)
			}
			if c > 0 && board[r][c-1] != '#' && node.childCnt > 0 {
				dfs(r, c-1, node)
			}
			if c+1 < cols && board[r][c+1] != '#' && node.childCnt > 0 {
				dfs(r, c+1, node)
			}
			board[r][c] = ch
		}
		if node.word == "" && node.childCnt == 0 {
			parent.children[idx] = nil
			parent.childCnt--
		}
	}

	for r := 0; r < rows && root.childCnt > 0; r++ {
		for c := 0; c < cols && root.childCnt > 0; c++ {
			if root.children[board[r][c]-'a'] != nil {
				dfs(r, c, root)
			}
		}
	}
	return res
}
