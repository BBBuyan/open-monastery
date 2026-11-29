package appmodels

import "example.com/open-monastery/internal/domain/enums"

type ReadingFilter struct {
	Status enums.ReadingStatus
	MonkId *int64
}
