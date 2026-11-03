package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/raphael-p/dash/internal/database"
	"github.com/raphael-p/dash/pkg/strutil"
	"github.com/raphael-p/dash/pkg/tcellutil"
	"github.com/rivo/tview"
)

type Table struct {
	*tview.Table
	idInput string
}

func NewTable(tasks []database.Task) *Table {
	table := tview.NewTable()

	for row, task := range tasks {
		var ts time.Time
		if task.CompletedAt.Valid {
			ts = task.CompletedAt.Time
		} else if task.PausedAt.Valid {
			ts = task.PausedAt.Time
		} else {
			ts = task.CreatedAt
		}

		idFormatted := fmt.Sprintf("[%d]", task.ID)
		idCell := tview.NewTableCell(idFormatted).SetReference(idFormatted)
		nameEscaped := tview.Escape(task.Name)
		nameCell := tview.NewTableCell(nameEscaped).SetExpansion(1).SetReference(nameEscaped)
		timeAgoCell := tview.NewTableCell(strutil.RelativeTime(ts)).SetTextColor(tcellutil.ColourCodeByAge(ts))
		table.SetCell(row, 0, idCell).SetCell(row, 1, nameCell).SetCell(row, 2, timeAgoCell)
	}

	t := &Table{table, ""}
	t.enableDynamicDisplayName()
	return t
}

func (t *Table) enableDynamicDisplayName() {
	var lastWidth int
	var lastInput string

	t.SetDrawFunc(func(screen tcell.Screen, x, y, width, height int) (int, int, int, int) {
		_, _, tabeWidth, _ := t.GetInnerRect()
		isWidthSame := tabeWidth == lastWidth || tabeWidth <= 0
		isInputSame := lastInput == t.idInput
		if isInputSame && isWidthSame {
			return x, y, width, height
		}
		lastInput = t.idInput
		lastWidth = tabeWidth

		_, _, firstCellWidth := t.GetCell(0, 0).GetLastPosition()
		_, _, thirdCellWidth := t.GetCell(0, 2).GetLastPosition()
		fixedWidth := firstCellWidth + thirdCellWidth
		separatorWidth := t.GetColumnCount()
		remainingWidth := max(tabeWidth-fixedWidth-separatorWidth, 4)

		for r := 0; r < t.GetRowCount(); r++ {
			idCell, nameCell := t.GetCell(r, 0), t.GetCell(r, 1)

			id, ok := idCell.GetReference().(string)
			if !ok {
				id = idCell.Text
			}
			name, ok := nameCell.GetReference().(string)
			if !ok {
				name = nameCell.Text
			}

			name = strutil.UnicodeTruncate(name, remainingWidth)
			if t.idInput != "" && !strings.HasPrefix(id, "["+t.idInput) {
				greyOut := func(s string) string { return fmt.Sprintf("[%s::b]%s[-:-:-]", tcell.ColorGray, s) }
				id = greyOut(id)
				name = greyOut(name)
			}
			idCell.SetText(id)
			nameCell.SetText(name)
		}

		return x, y, width, height
	})
}

func (t *Table) SetIDInput(idInput string) {
	t.idInput = idInput
}

func (t *Table) Scroll(direction ScrollDirection) bool {
	offset, _ := t.GetOffset()

	if direction == ScrollDown {
		// determine whether to fetch the next page
		rowCount := t.GetRowCount()
		_, _, _, height := t.GetInnerRect()
		if offset+height >= rowCount {
			return true
		}
		t.SetOffset(offset+1, 0)
	} else {
		// determine whether to fetch the previous page
		if offset == 0 {
			return true
		}
		t.SetOffset(offset-1, 0)
	}
	return false
}
