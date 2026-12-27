package availability

import (
	"sort"
	"time"
)

type Slot struct {
    StartTime time.Time `json:"start_time"`
    EndTime   time.Time `json:"end_time"`
    Available bool      `json:"available"`
}

// GenerateSlots computes all slots for a given working window, duration and buffer.
// It excludes the occupied intervals (from existing appointments and blocked slots).
func GenerateSlots(
    dayStart, dayEnd time.Time,
    duration, buffer int,
    occupied [][2]time.Time,
) []Slot {
    if duration <= 0 {
        return nil
    }
    step := time.Duration(duration+buffer) * time.Minute

    // sort occupied
    sort.Slice(occupied, func(i, j int) bool {
        return occupied[i][0].Before(occupied[j][0])
    })

    var slots []Slot
    cursor := dayStart
    for !cursor.Add(time.Duration(duration)*time.Minute).After(dayEnd) {
        slotStart := cursor
        slotEnd := cursor.Add(time.Duration(duration) * time.Minute)
        available := true

        // check overlap with occupied
        for _, occ := range occupied {
            if slotStart.Before(occ[1]) && slotEnd.After(occ[0]) {
                available = false
                break
            }
        }
        slots = append(slots, Slot{
            StartTime: slotStart,
            EndTime:   slotEnd,
            Available: available,
        })
        cursor = cursor.Add(step)
    }
    return slots
}