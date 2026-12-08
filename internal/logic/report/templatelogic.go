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
		{"什么时候填写", "同一代理商、广告主、日期和任务下有多条结算明细时，为每条明细填写不同的 fix。"},
		{"怎么填写", "可以使用渠道标识或固定编号。再次上传时，同一条明细沿用原来的 fix。"},
		{"入库规则", "即使由不同账号或文件上传，前四项和 fix 都相同就更新该条明细。前四项相同但 fix 不同的明细分别入库。"},
		{"注意", "列名使用小写 fix。缺少这一列和单元格留空视为同一个空标识。"},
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
