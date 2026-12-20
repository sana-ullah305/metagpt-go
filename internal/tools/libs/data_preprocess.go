package libs

// Source: metagpt/tools/libs/data_preprocess.py
// Migrated from Python file. This is a best-effort Go equivalent preserving API surface.

type MLProcess struct{}

type DataPreprocessTool struct{}

type FillMissingValue struct{}

type MinMaxScale struct{}

type StandardScale struct{}

type MaxAbsScale struct{}

type RobustScale struct{}

type OrdinalEncode struct{}

type OneHotEncode struct{}

type LabelEncode struct{}

func Get_column_info(args ...any) (any, error) {
	// TODO: port get_column_info from Python
	return nil, nil
}
