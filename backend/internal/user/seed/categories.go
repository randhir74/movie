// Package seed holds the data the platform starts with.
package seed

import "backend/internal/user/models"

// LaunchCategories are the creator categories added on startup if missing
// (OQ-012). Changing a category later is done in the database, not here.
var LaunchCategories = []models.Category{
	{Slug: "acting", Name: "Acting", SortOrder: 1, IsActive: true},
	{Slug: "dancing", Name: "Dancing", SortOrder: 2, IsActive: true},
	{Slug: "comedy", Name: "Comedy", SortOrder: 3, IsActive: true},
	{Slug: "storytelling", Name: "Storytelling", SortOrder: 4, IsActive: true},
	{Slug: "direction", Name: "Direction", SortOrder: 5, IsActive: true},
	{Slug: "casting", Name: "Casting", SortOrder: 6, IsActive: true},
	{Slug: "cinematography", Name: "Cinematography", SortOrder: 7, IsActive: true},
	{Slug: "screenwriting", Name: "Screenwriting", SortOrder: 8, IsActive: true},
	{Slug: "editing", Name: "Editing", SortOrder: 9, IsActive: true},
	{Slug: "music", Name: "Music", SortOrder: 10, IsActive: true},
	{Slug: "choreography", Name: "Choreography", SortOrder: 11, IsActive: true},
	{Slug: "makeup", Name: "Makeup", SortOrder: 12, IsActive: true},
}
