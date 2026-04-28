package service

import (
	"context"

	"poi-manager/internal/model"
	"poi-manager/internal/repository"
)

type PoiService struct {
	repo *repository.Queries
}

func NewPoiService(repo *repository.Queries) *PoiService {
	return &PoiService{repo: repo}
}

func (s *PoiService) CreatePoi(ctx context.Context, poi model.Poi, user string, tenant string) (*model.Poi, error) {
	// Convert pb request to model
	created, err := s.repo.CreatePOI(ctx, repository.CreatePOIParams{
		Name:        poi.Name,
		Description: poi.Description,
		Latitude:    poi.Latitude,
		Longitude:   poi.Longitude,
		User:        user,
		Tenant:      tenant,
	})
	if err != nil {
		return nil, err
	}
	// Convert model to
	dao := &repository.PoiDao{
		Poi: created,
	}
	model := dao.ToModel()
	return &model, nil
}

func (s *PoiService) CreatePois(ctx context.Context, pois []model.Poi) ([]model.Poi, error) {

	names := make([]string, len(pois))
	descriptions := make([]string, len(pois))
	latitudes := make([]float64, len(pois))
	longitudes := make([]float64, len(pois))
	users := make([]string, len(pois))
	tenants := make([]string, len(pois))
	for i, poi := range pois {
		names[i] = poi.Name
		if poi.Description == nil {
			descriptions[i] = ""
		} else {
			descriptions[i] = *poi.Description
		}
		latitudes[i] = poi.Latitude
		longitudes[i] = poi.Longitude
		users[i] = poi.User
		tenants[i] = poi.Tenant
	}

	created, err := s.repo.CreatePOIs(ctx, repository.CreatePOIsParams{
		Names:        names,
		Descriptions: descriptions,
		Latitudes:    latitudes,
		Longitudes:   longitudes,
		Users:        users,
		Tenants:      tenants,
	})
	if err != nil {
		return nil, err
	}
	createdPois := make([]model.Poi, 0, len(created))
	for _, m := range created {
		dao := &repository.PoiDao{
			Poi: m,
		}
		createdPois = append(createdPois, dao.ToModel())
	}
	return createdPois, nil
}

func (s *PoiService) GetPoi(ctx context.Context, id int32, tenant string) (*model.Poi, error) {
	result, err := s.repo.GetPOI(ctx, repository.GetPOIParams{ID: id, Tenant: tenant})
	if err != nil {
		return nil, err
	}
	poi := repository.PoiDao{
		Poi: result,
	}
	model := poi.ToModel()
	return &model, nil
}

func (s *PoiService) ListPois(ctx context.Context, limit int32, offset int32, tenant string) ([]model.Poi, error) {
	if limit <= 0 {
		limit = -1
	}
	if offset < 0 {
		offset = 0
	}
	pois, err := s.repo.ListPOIs(ctx, repository.ListPOIsParams{
		Tenant: tenant,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	poisList := make([]model.Poi, 0, len(pois))
	for _, m := range pois {
		dao := &repository.PoiDao{
			Poi: m,
		}
		poisList = append(poisList, dao.ToModel())
	}
	return poisList, nil
}

func (s *PoiService) UpdatePoi(ctx context.Context, poi model.Poi, user string, tenant string) (*model.Poi, error) {

	updated, err := s.repo.UpdatePOI(ctx, repository.UpdatePOIParams{
		ID:          poi.ID,
		Name:        poi.Name,
		Description: poi.Description,
		Latitude:    poi.Latitude,
		Longitude:   poi.Longitude,
		User:        user,
		Tenant:      tenant,
	})
	if err != nil {
		return nil, err
	}
	dao := &repository.PoiDao{
		Poi: updated,
	}
	model := dao.ToModel()
	return &model, nil
}

func (s *PoiService) DeletePoi(ctx context.Context, id int32, user string, tenant string) error {
	return s.repo.DeletePOI(ctx, repository.DeletePOIParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
}

func (s *PoiService) ListPoisGeoJSONByBBox(ctx context.Context, minLat, maxLat, minLon, maxLon float64, tenant string) ([]byte, error) {
	return s.repo.ListPOIsGeoJSONByBBox(ctx, repository.ListPOIsGeoJSONByBBoxParams{
		MinLat: minLat,
		MaxLat: maxLat,
		MinLon: minLon,
		MaxLon: maxLon,
		Tenant: tenant,
	})
}
