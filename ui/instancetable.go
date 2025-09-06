// tview table for displayin encore instances represented by EncoreInstanceImpl
package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/grusell/encore-tui/internal/config"
	"github.com/rivo/tview"
)

type InstanceTable struct {
	*tview.Table
	clusters []config.EncoreCluster
	pages    *tview.Pages
	name     string
}

func NewInstanceTable(name string, pages *tview.Pages) *InstanceTable {
	it := &InstanceTable{
		Table: tview.NewTable().SetSelectable(true, false),
		pages: pages,
		name:  name,
	}

	it.SetBorder(true)
	it.SetTitle("Encore Instances")

	// Set up headers
	it.SetCell(0, 0, tview.NewTableCell("URL").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	it.SetCell(0, 1, tview.NewTableCell("Auth Header").SetTextColor(tcell.ColorYellow).SetSelectable(false))

	return it
}

func (it *InstanceTable) SetClusters(clusters []config.EncoreCluster) {
	it.clusters = clusters

	// Clear existing rows except headers
	for row := 1; row < it.GetRowCount(); row++ {
		it.RemoveRow(row)
	}

	// Populate table with instance data
	for i, cluster := range clusters {
		row := i + 1
		it.SetCell(row, 0, tview.NewTableCell(cluster.GetUrl()).SetExpansion(2))
		it.SetCell(row, 1, tview.NewTableCell(cluster.GetAuthHeader()).SetExpansion(1))
	}
}

func (it *InstanceTable) GetSelectedCluster() config.EncoreCluster {
	row, _ := it.GetSelection()
	if row <= 0 || row > len(it.clusters) {
		return nil
	}
	return it.clusters[row-1]
}

func (it *InstanceTable) Show() {
	it.SetTitle("Instances")
	x, y, w, h := it.pages.GetRect()
	it.SetRect(x+2, y+2, w-4, h-4)
	it.pages.ShowPage(it.name)
}
