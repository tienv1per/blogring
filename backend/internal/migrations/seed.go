package migrations

import (
	"log"

	"github.com/blogring/backend/internal/models"
	"gorm.io/gorm"
)

type SeedAccount struct {
	Username    string
	Password    string
	DisplayName string
	Role        string
}

var DefaultSeeds = []SeedAccount{
	{Username: "admin", Password: "Admin@123", DisplayName: "Admin", Role: "superadmin"},
	{Username: "tien", Password: "Tien@123", DisplayName: "Tien Nguyen", Role: "admin"},
	{Username: "editor", Password: "Editor@123", DisplayName: "Editor", Role: "admin"},
}

func SeedAdmins(db *gorm.DB, seeds []SeedAccount) error {
	for _, seed := range seeds {
		var existing models.Admin
		result := db.Where("username = ?", seed.Username).First(&existing)
		if result.Error == nil {
			log.Printf("Admin '%s' already exists, skipping", seed.Username)
			continue
		}

		admin := models.Admin{
			Username:    seed.Username,
			DisplayName: seed.DisplayName,
			Role:        seed.Role,
		}

		if err := admin.SetPassword(seed.Password); err != nil {
			return err
		}

		if err := db.Create(&admin).Error; err != nil {
			return err
		}

		log.Printf("Created admin: %s (%s)", admin.Username, admin.Role)
	}

	return nil
}

func SeedCategories(db *gorm.DB) error {
	categories := []models.Category{
		{Name: "Distributed Systems", Slug: "distributed-systems", Description: strPtr("Consensus, replication, and distributed computation")},
		{Name: "Storage Engines", Slug: "storage-engines", Description: strPtr("LSM trees, B-trees, and database internals")},
		{Name: "Messaging Systems", Slug: "messaging-systems", Description: strPtr("Kafka, Pulsar, NATS, and message queues")},
		{Name: "Performance Engineering", Slug: "performance-engineering", Description: strPtr("Benchmarks, profiling, and optimization")},
		{Name: "Concurrency", Slug: "concurrency", Description: strPtr("Lock-free data structures, concurrent programming models")},
		{Name: "Paper Notes", Slug: "paper-notes", Description: strPtr("Academic paper summaries and analysis")},
	}

	for _, cat := range categories {
		var existing models.Category
		if db.Where("slug = ?", cat.Slug).First(&existing).Error == nil {
			continue
		}
		if err := db.Create(&cat).Error; err != nil {
			return err
		}
	}

	return nil
}

func SeedTags(db *gorm.DB) error {
	tags := []models.Tag{
		{Name: "Raft", Slug: "raft", Color: strPtr("#3B82F6")},
		{Name: "Paxos", Slug: "paxos", Color: strPtr("#8B5CF6")},
		{Name: "Kafka", Slug: "kafka", Color: strPtr("#EF4444")},
		{Name: "Low Latency", Slug: "low-latency", Color: strPtr("#F59E0B")},
		{Name: "Lock-Free", Slug: "lock-free", Color: strPtr("#10B981")},
		{Name: "Go", Slug: "go", Color: strPtr("#06B6D4")},
		{Name: "Rust", Slug: "rust", Color: strPtr("#D97706")},
		{Name: "C++", Slug: "cpp", Color: strPtr("#6366F1")},
		{Name: "Java", Slug: "java", Color: strPtr("#EC4899")},
		{Name: "HFT", Slug: "hft", Color: strPtr("#14B8A6")},
		{Name: "Backend", Slug: "backend", Color: strPtr("#F43F5E")},
		{Name: "Distributed System", Slug: "distributed-system", Color: strPtr("#8B5CF6")},
	}

	for _, tag := range tags {
		var existing models.Tag
		if db.Where("slug = ?", tag.Slug).First(&existing).Error == nil {
			continue
		}
		if err := db.Create(&tag).Error; err != nil {
			return err
		}
	}

	return nil
}

func RunSeeds(db *gorm.DB) error {
	if err := SeedAdmins(db, DefaultSeeds); err != nil {
		return err
	}
	if err := SeedCategories(db); err != nil {
		return err
	}
	if err := SeedTags(db); err != nil {
		return err
	}
	return nil
}

func strPtr(s string) *string {
	return &s
}
