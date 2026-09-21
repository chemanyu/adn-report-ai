package report

import (
	"github.com/xuri/excelize/v2"
)

func (l *ReportLogic) Template() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	headers := []any{"代理商", "广告主", "日期", "任务名称", "结算数", "结算单价", "结算金额", "fix"}
	sample := []any{"示例代理商", "示例广告主", "2026-08-23", "示例任务", 100, "0.30", "30.00", "1"}
	if err := f.SetSheetRow("Sheet1", "A1", &headers); err != nil {
		return nil, err
	}
	if err := f.SetSheetRow("Sheet1", "A2", &sample); err != nil {
		return nil, err
	}
	if err := f.AddComment("Sheet1", excelize.Comment{
		Cell:   "H1",
		Author: "ADN 结算平台",
		Text:   "可选。前四项相同但要保留多条记录时，填写不同标识（如渠道A/渠道B）。后续更新同一记录时保持一致；不需要区分可留空或删除此列。",
	}); err != nil {
		return nil, err
	}
	if err := f.AddComment("Sheet1", excelize.Comment{
		Cell:   "H2",
		Author: "ADN 结算平台",
		Text:   "示例值，请替换或删除示例行后再上传。",
	}); err != nil {
		return nil, err
	}
	if _, err := f.NewSheet("填写说明"); err != nil {
		return nil, err
	}
	instructions := [][]any{
		{"fix 列使用说明"},
		{"什么时候填写", "默认可以不填。只有前四项完全相同、但需要保留多条不同业务记录时，才填写 fix。"},
		{"怎么填写", "为每条记录填写不同且稳定的标识，例如 渠道A、渠道B；同一记录后续更新时必须继续使用原来的 fix。"},
		{"不需要区分时", "删除 fix 列或将其留空即可；缺少 fix 列和空 fix 会按同一种情况匹配。"},
		{"注意", "列名必须是小写 fix。fix 只用于区分记录，不要填写会随结算变化的数量、单价或金额。"},
	}
	for i, row := range instructions {
		cell, err := excelize.JoinCellName("A", i+1)
		if err != nil {
			return nil, err
		}
		if err := f.SetSheetRow("填写说明", cell, &row); err != nil {
			return nil, err
		}
	}
	if err := f.SetColWidth("填写说明", "A", "A", 18); err != nil {
		return nil, err
	}
	if err := f.SetColWidth("填写说明", "B", "B", 80); err != nil {
		return nil, err
	}
	b, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
