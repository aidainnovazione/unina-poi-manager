package dtos

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"poi-manager/internal/model"
	"poi-manager/internal/pb"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type PoiDTO struct {
	*pb.Poi
}

func (p *PoiDTO) FromModel(model *model.Poi) {
	desc := wrapperspb.String("")
	if model.Description != nil {
		desc = wrapperspb.String(*model.Description)
	}
	p.Poi = &pb.Poi{
		Id:          model.ID,
		Name:        model.Name,
		Description: desc,
		Latitude:    model.Latitude,
		Longitude:   model.Longitude,
		CreatedAt:   timestamppb.New(model.CreatedAt),
		UpdatedAt:   timestamppb.New(model.UpdatedAt),
		User:        model.User,
		Tenant:      model.Tenant,
	}
}

func (p *PoiDTO) ToModel() model.Poi {
	if p.Poi == nil {
		return model.Poi{}
	}
	desc := p.Poi.Description.GetValue()
	var descPtr *string
	if desc != "" {
		descPtr = &desc
	}
	return model.Poi{
		ID:          p.Poi.Id,
		Name:        p.Poi.Name,
		Description: descPtr,
		Latitude:    p.Poi.Latitude,
		Longitude:   p.Poi.Longitude,
		CreatedAt:   p.Poi.CreatedAt.AsTime(),
		UpdatedAt:   p.Poi.UpdatedAt.AsTime(),
		User:        p.Poi.User,
		Tenant:      p.Poi.Tenant,
	}
}

func (p *PoiDTO) ReadCSV(data []byte) ([]*PoiDTO, error) {
	csvReader := csv.NewReader(bytes.NewReader(data))
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read csv: %w", err)
	}

	var pois []*PoiDTO
	for i, record := range records {
		if i == 0 {
			// skip header
			continue
		}
		if len(record) < 3 {
			return nil, fmt.Errorf("invalid record on line %d: %v", i+1, record)
		}

		name := strings.TrimSpace(record[0])
		desc := strings.TrimSpace(record[1])
		latStr := strings.ReplaceAll(record[2], ",", ".")
		lonStr := strings.ReplaceAll(record[3], ",", ".")

		lat, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid latitude on line %d: %w", i+1, err)
		}
		lon, err := strconv.ParseFloat(lonStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid longitude on line %d: %w", i+1, err)
		}

		dto := &PoiDTO{
			Poi: &pb.Poi{
				Name:        name,
				Description: wrapperspb.String(desc),
				Latitude:    lat,
				Longitude:   lon,
			},
		}
		pois = append(pois, dto)
	}
	return pois, nil
}

func (p *PoiDTO) ReadXLS(data []byte) ([]*PoiDTO, error) {
	// Open Excel file from byte data
	reader := bytes.NewReader(data)
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer f.Close()

	// Get first sheet name
	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows: %w", err)
	}

	var pois []*PoiDTO

	for i, row := range rows {
		if i == 0 {
			// Skip header
			continue
		}

		// Pad missing cells
		for len(row) < 6 {
			row = append(row, "")
		}

		name := strings.TrimSpace(row[0])
		description := strings.TrimSpace(row[1])

		latStr := strings.ReplaceAll(row[2], ",", ".")
		lonStr := strings.ReplaceAll(row[3], ",", ".")

		lat, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid latitude at row %d: %w", i+1, err)
		}

		lon, err := strconv.ParseFloat(lonStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid longitude at row %d: %w", i+1, err)
		}

		dto := &PoiDTO{
			Poi: &pb.Poi{
				Name:        name,
				Description: wrapperspb.String(description),
				Latitude:    lat,
				Longitude:   lon,
			},
		}
		pois = append(pois, dto)
	}

	return pois, nil
}
