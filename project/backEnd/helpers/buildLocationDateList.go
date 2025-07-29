package helpers

import (
    "encoding/json"
    "fmt"
    "net/http"
    "sort"

    "groupie-tracker/project"
)

func BuildLocationDateList(idx int) []project.LocDate {
    type RelationResponse struct {
        Index []project.RelationEntry `json:"index"`
    }

    resp, err := http.Get(project.API + "/relation")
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

    // 1. Extract and sort all locations
    keys := make([]string, 0, len(relation.DatesLocations))
    for loc := range relation.DatesLocations {
        keys = append(keys, loc)
    }
    sort.Strings(keys)

    // 2. Build locDates in deterministic order
    locDates := make([]project.LocDate, 0, len(keys))
    for _, loc := range keys {
        dates := relation.DatesLocations[loc]
        sort.Strings(dates) // also sort dates chronologically
        locDates = append(locDates, project.LocDate{
            Location: loc,
            Dates:    dates,
        })
    }

    return locDates
}