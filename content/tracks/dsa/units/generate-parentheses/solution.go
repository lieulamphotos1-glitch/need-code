package generateparentheses

func generateParenthesis(n int) []string {
	var res []string
	buf := make([]byte, 0, 2*n)

	var dfs func(open, close int)
	dfs = func(open, close int) {
		if len(buf) == 2*n {
			res = append(res, string(buf))
			return
		}
		if open < n {
			buf = append(buf, '(')
			dfs(open+1, close)
			buf = buf[:len(buf)-1]
		}
		if close < open {
			buf = append(buf, ')')
			dfs(open, close+1)
			buf = buf[:len(buf)-1]
		}
	}

	dfs(0, 0)
	return res
}
