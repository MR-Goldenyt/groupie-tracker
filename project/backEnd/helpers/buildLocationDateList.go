package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"groupie-tracker/project"
)

func BuildLocationDateList(idx int) []project.LocDate {
	type RelationResponse struct {
		Index []project.RelationEntry `json:"index"`
	}

	resp, err := http.Get(project.API+"/relation")
	if err != nil {
		fmt.Println("Error fetching relation data:", err)
		return nil
	}
	defer resp.Body.Close()

	var data RelationResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		fmt.Println("Error decoding JSON:", err)
		return nil
	}

	if idx < 0 || idx >= len(data.Index) {
		return nil
	}

	relation := data.Index[idx]

	var locDates []project.LocDate
	for location, dates := range relation.DatesLocations {
		locDates = append(locDates, project.LocDate{
			Location: location,
			Dates:    dates,
		})
	}

	return locDates
}
