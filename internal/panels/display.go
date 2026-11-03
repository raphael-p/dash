package panels

import (
	"errors"
	"fmt"

	"github.com/raphael-p/dash/internal/components"
	"github.com/raphael-p/dash/internal/database"
	"github.com/raphael-p/dash/pkg/strutil"
	"github.com/rivo/tview"
)

const minimumTasksPerPage int = 5

type taskPage struct {
	lastTask database.Task
	hasNext  bool
}

type displayPanelTab struct {
	pages            map[uint]taskPage
	currentPageIndex uint
	pageSize         int
}

func newDisplayPanelTab() *displayPanelTab {
	return &displayPanelTab{map[uint]taskPage{}, 0, minimumTasksPerPage}
}

type DisplayPanel struct {
	frame        *components.Frame
	activeTab    *displayPanelTab
	completedTab *displayPanelTab
	pausedTab    *displayPanelTab
	mode         database.TaskMode
}

func NewDisplayPanel() *DisplayPanel {
	frame := components.NewFrame()
	return &DisplayPanel{frame, newDisplayPanelTab(), newDisplayPanelTab(), newDisplayPanelTab(), database.ActiveTasks}
}

func (dp *DisplayPanel) GetPrimitive() tview.Primitive {
	return dp.frame
}

func (dp *DisplayPanel) SetPrimitive(primitive tview.Primitive) *DisplayPanel {
	dp.frame.Clear().SetPrimitive(primitive)
	return dp
}

func (dp *DisplayPanel) GetTaskMode() database.TaskMode {
	return dp.mode
}

func (dp *DisplayPanel) HasTasks() bool {
	for _, page := range dp.getTab().pages {
		if page.lastTask.ID != 0 {
			return true
		}
	}
	return false
}

func (dp *DisplayPanel) getTab() *displayPanelTab {
	switch dp.mode {
	case database.CompletedTasks:
		return dp.completedTab
	case database.PausedTasks:
		return dp.pausedTab
	default:
		return dp.activeTab
	}
}

func (dp *DisplayPanel) ToggleTaskMode() {
	dp.mode = dp.mode.GetNext()
}

func (dp *DisplayPanel) ResetPagination() {
	dp.mode = database.ActiveTasks
	dp.getTab().currentPageIndex = 0
}

func (dp *DisplayPanel) GetCurrentPage() error {
	return dp.listTasks(dp.getTab().currentPageIndex, false)
}

func (dp *DisplayPanel) getPreviousPage() error {
	tab := dp.getTab()
	if tab.currentPageIndex == 0 {
		return nil // intentional noop
	}

	pageIndex := tab.currentPageIndex - 1
	err := dp.listTasks(pageIndex, true)
	if err == nil {
		tab.currentPageIndex = pageIndex
	}
	return err
}

func (dp *DisplayPanel) getNextPage() error {
	tab := dp.getTab()
	currentPage := tab.pages[tab.currentPageIndex]
	if !currentPage.hasNext {
		return nil // intentional noop
	}

	pageIndex := tab.currentPageIndex + 1
	err := dp.listTasks(pageIndex, false)
	if err == nil {
		tab.currentPageIndex = pageIndex
	}
	return err
}

func (dp *DisplayPanel) SetTitle(title string) *DisplayPanel {
	dp.frame.SetTitle(tview.Escape(title))
	return dp
}

func (dp *DisplayPanel) listTasks(pageIndex uint, scrollToEnd bool) error {
	dp.SetTitle(fmt.Sprintf(" %s Tasks (page %d) ", dp.mode.ToString(), pageIndex+1))

	tab := dp.getTab()
	if pageIndex == 0 {
		tab.pageSize = max(dp.frame.GetAvailableRows(), minimumTasksPerPage)
	}
	lastTask, limit := tab.pages[pageIndex-1].lastTask, max(minimumTasksPerPage, tab.pageSize)
	tasks, hasNext, err := database.GetTasksPaginated(dp.mode, lastTask, limit)
	if err != nil {
		return fmt.Errorf("could not retrieve tasks: %w", err)
	}

	if len(tasks) == 0 {
		delete(tab.pages, pageIndex)
		if pageIndex == 0 {
			dp.SetPrimitive(tview.NewTextView().SetText("No tasks. Good job :)"))
			return nil
		}
		return dp.listTasks(pageIndex-1, scrollToEnd)
	}

	// store pagination metadata
	tab.pages[pageIndex] = taskPage{tasks[len(tasks)-1], hasNext}

	table := components.NewTable(tasks)
	dp.SetPrimitive(table)
	if pageIndex > 0 {
		dp.frame.AddHeader("↑ previous page")
	}
	if hasNext {
		dp.frame.AddFooter("↓ next page")
	}
	if scrollToEnd {
		table.ScrollToEnd()
	} else {
		table.ScrollToBeginning()
	}
	return nil
}

func (dp *DisplayPanel) ShowTask(task database.Task) {
	dp.SetTitle(fmt.Sprintf(" Task %d: %s ", task.ID, task.Name))
	textView := tview.NewTextView()
	dp.SetPrimitive(textView)
	if task.Description != "" {
		fmt.Fprintf(textView, "%s\n\n", task.Description)
	}

	dp.frame.AddDateFooter(strutil.FormatTime(task.UpdatedAt), "updated at")
	dp.frame.AddDateFooter(strutil.FormatTime(task.CompletedAt), "completed at")
	dp.frame.AddDateFooter(strutil.FormatTime(task.PausedAt), "paused at")
}

func (dp *DisplayPanel) ScrollTable(direction components.ScrollDirection) error {
	table, ok := dp.frame.GetPrimitive().(*components.Table)
	if !ok {
		return errors.New("task list is not available")
	}
	if table.Scroll(components.ScrollDirection(direction)) {
		if direction == components.ScrollDown {
			return dp.getNextPage()
		} else {
			return dp.getPreviousPage()
		}
	}
	return nil
}

func (dp *DisplayPanel) ScrollTask(direction components.ScrollDirection) error {
	textView, ok := dp.frame.GetPrimitive().(*tview.TextView)
	if !ok {
		return errors.New("task is not available")
	}
	offset, _ := textView.GetScrollOffset()
	if direction == components.ScrollDown {
		textView.ScrollTo(offset+1, 0)
	} else if offset != 0 {
		textView.ScrollTo(offset-1, 0)
	}
	return nil
}

func (dp *DisplayPanel) SetTableInputFilter(idInput string) error {
	table, ok := dp.frame.GetPrimitive().(*components.Table)
	if !ok {
		return errors.New("task list is not available")
	}
	table.SetIDInput(idInput)
	return nil
}
