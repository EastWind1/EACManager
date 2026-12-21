package attach

import (
	"backend-go/pkg/errs"

	"github.com/xuri/excelize/v2"
)

func ParseExcel(path string) ([][]string, error) {
	file, err := excelize.OpenFile(path)
	if err != nil {
		return nil, errs.NewFileOpError("", path, err)
	}
	defer file.Close()
	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return nil, errs.NewFileOpError("Excel 为空", path)
	}
	rows, err := file.GetRows(sheets[0])
	if err != nil {
		return nil, errs.NewFileOpError("", path, err)
	}
	var res [][]string
	for _, row := range rows {
		var curRow []string
		for _, colCell := range row {
			curRow = append(curRow, colCell)
		}
		res = append(res, curRow)
	}
	return res, nil
}

func GenerateExcelFromList(rows [][]string, targetPath string) error {
	if len(rows) == 0 {
		return nil
	}
	if !Exists(targetPath) {
		if err := CreateParentDirs(targetPath); err != nil {
			return err
		}
		if err := CreateFile(targetPath); err != nil {
			return err
		}
	}
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", "导出结果"); err != nil {
		return errs.NewFileOpError("", targetPath, err)
	}
	index, err := f.GetSheetIndex("导出结果")
	if err != nil {
		return errs.NewFileOpError("", targetPath, err)
	}
	// 冻结首行
	if err = f.SetPanes("导出结果", &excelize.Panes{
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
		Freeze:      true,
	}); err != nil {
		return errs.NewFileOpError("", targetPath, err)
	}
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#90EE90"},
			Pattern: 1,
		},
	})
	if err != nil {
		return errs.NewFileOpError("", targetPath, err)
	}
	for i, row := range rows {
		for j, cell := range row {
			cellIndex, err := excelize.CoordinatesToCellName(j+1, i+1)
			if err != nil {
				return errs.NewFileOpError("", targetPath, err)
			}
			// 表头设置样式
			if i == 0 {
				if err = f.SetCellStyle("导出结果", cellIndex, cellIndex, headerStyle); err != nil {
					return errs.NewFileOpError("", targetPath, err)
				}
			}
			if err = f.SetCellValue("导出结果", cellIndex, cell); err != nil {
				return errs.NewFileOpError("", targetPath, err)
			}
		}

	}
	f.SetActiveSheet(index)
	if err = f.SaveAs(targetPath); err != nil {
		return errs.NewFileOpError("", targetPath, err)
	}
	return nil
}
