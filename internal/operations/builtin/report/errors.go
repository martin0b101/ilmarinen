package report


import "errors"


var ErrInvalidFormat = errors.New("invalid format")
var ErrInvalidData = errors.New("invalid report data")
var ErrMissingPDFGenerator = errors.New("pdf generator missing")
var ErrMissingExcelGenerator = errors.New("excel generator missing")