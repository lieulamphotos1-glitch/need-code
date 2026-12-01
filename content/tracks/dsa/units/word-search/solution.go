package wordsearch

func exist(board [][]byte, word string) bool {
	if len(word) == 0 {
		return true
	}
	rows := len(board)
	if rows == 0 || len(board[0]) == 0 {
		return false
	}
	cols := len(board[0])
	if len(word) > rows*cols {
		return false
	}

	var freq [256]int
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			freq[board[r][c]]++
		}
	}
	for i := 0; i < len(word); i++ {
		freq[word[i]]--
		if freq[word[i]] < 0 {
			return false
		}
	}

	var dfs func(r, c, idx int) bool
	dfs = func(r, c, idx int) bool {
		if idx == len(word) {
			return true
		}
		if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != word[idx] {
			return false
		}
		saved := board[r][c]
		board[r][c] = '#'
		found := dfs(r+1, c, idx+1) ||
			dfs(r-1, c, idx+1) ||
			dfs(r, c+1, idx+1) ||
			dfs(r, c-1, idx+1)
		board[r][c] = saved
		return found
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if board[r][c] == word[0] && dfs(r, c, 0) {
				return true
			}
		}
	}
	return false
}
