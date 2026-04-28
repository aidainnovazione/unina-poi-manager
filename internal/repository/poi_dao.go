package repository

import "poi-manager/internal/model"

type PoiDao struct {
	Poi
}

func (dao *PoiDao) FromModel(model *model.Poi) {
	dao.ID = model.ID
	dao.Name = model.Name
	dao.Description = model.Description
	dao.Latitude = model.Latitude
	dao.Longitude = model.Longitude
}

func (dao *PoiDao) ToModel() model.Poi {

	return model.Poi{
		ID:          dao.ID,
		Name:        dao.Name,
		Description: dao.Description,
		Latitude:    dao.Latitude,
		Longitude:   dao.Longitude,
		CreatedAt:   dao.CreatedAt,
		UpdatedAt:   dao.UpdatedAt,
		User:        dao.User,
		Tenant:      dao.Tenant,
	}
}
