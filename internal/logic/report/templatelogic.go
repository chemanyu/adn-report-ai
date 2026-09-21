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
		{"什么时候填写", "当前四项相同的多行需要在同一个文件中同时通过校验时填写不同 fix。"},
		{"怎么填写", "为同一文件内的重复前四项填写不同标识，例如 渠道A、渠道B。"},
		{"入库规则", "fix 不参与业务匹配；不同文件或账号只要前四项相同，就会更新同一条记录，fix 也随整行更新。"},
		{"注意", "列名必须是小写 fix。缺少 fix 列和空 fix 在文件查重时等价。"},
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
