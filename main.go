package main
import ("bufio";"fmt";"os";"strings")
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	type hunk struct{ oldStart, oldLines, newStart, newLines int; adds, dels int }
	type fileDiff struct{ oldFile, newFile string; hunks []hunk; totalAdds, totalDels int }
	var files []*fileDiff
	var cur *fileDiff
	var curHunk *hunk
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "diff --git ") {
			if cur != nil && curHunk != nil { cur.hunks = append(cur.hunks, *curHunk); curHunk = nil }
			if cur != nil { files = append(files, cur) }
			cur = &fileDiff{}
			fmt.Sscanf(line, "diff --git %s %s", &cur.oldFile, &cur.newFile)
			curHunk = nil
		} else if strings.HasPrefix(line, "@@") {
			if cur != nil && curHunk != nil { cur.hunks = append(cur.hunks, *curHunk) }
			_, _, _, _, os, ol, ns, nl := 0, 0, 0, 0, 0, 0, 0, 0
			fmt.Sscanf(line, "@@ -%d,%d +%d,%d @@", &os, &ol, &ns, &nl)
			curHunk = &hunk{oldStart: os, oldLines: ol, newStart: ns, newLines: nl}
		} else if strings.HasPrefix(line, "--- ") {
			// old file header
		} else if strings.HasPrefix(line, "+++ ") {
			// new file header
		} else if cur != nil && curHunk != nil {
			if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") { curHunk.adds++; cur.totalAdds++ }
			if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") { curHunk.dels++; cur.totalDels++ }
		}
	}
	if cur != nil {
		if curHunk != nil { cur.hunks = append(cur.hunks, *curHunk) }
		files = append(files, cur)
	}
	fmt.Println(`[`)
	for i, f := range files {
		if i > 0 { fmt.Println(",") }
		fmt.Printf(`{"old":"%s","new":"%s","additions":%d,"deletions":%d,"hunks":%d}`, f.oldFile, f.newFile, f.totalAdds, f.totalDels, len(f.hunks))
	}
	fmt.Println(`]`)
}
