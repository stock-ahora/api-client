package ETL_service

import (
	"gorm.io/gorm"
)

type EtlService interface {
	processEtl()
}

type etlService struct {
	dbTransactional *gorm.DB
	dbStart         *gorm.DB
}

func NewEtlService(dbTransactional *gorm.DB, dbStart *gorm.DB) EtlService {
	return &etlService{dbTransactional: dbTransactional, dbStart: dbStart}
}

func (e etlService) processEtl() {
	//TODO implement me
	panic("implement me")
}
