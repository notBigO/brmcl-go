package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/metro/platform/internal/config"
	"github.com/metro/platform/internal/database"
	"github.com/metro/platform/internal/models"
	"github.com/metro/platform/internal/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Config load failed: %v", err)
	}

	logger, _ := utils.NewLogger(cfg.App.Env)
	db, err := database.NewPostgresDB(cfg, logger)
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("Running database seeds...")

	if err := seedStations(db); err != nil {
		log.Fatalf("Station seed failed: %v", err)
	}

	if err := seedFareRules(db); err != nil {
		log.Fatalf("Fare rules seed failed: %v", err)
	}

	if err := seedTrains(db); err != nil {
		log.Fatalf("Train seed failed: %v", err)
	}

	if err := seedAdminUser(db); err != nil {
		log.Fatalf("Admin user seed failed: %v", err)
	}

	if err := seedSampleSchedules(db); err != nil {
		log.Fatalf("Schedule seed failed: %v", err)
	}

	log.Println("✅ Seed completed successfully!")
	os.Exit(0)
}

func seedStations(db *gorm.DB) error {
	stations := []models.Station{
		// ─── Purple Line (East-West): Challaghatta ↔ Whitefield (Kadugodi) ──────
		{Code: "PL01", Name: "Challaghatta", NameKannada: "ಚಲ್ಲಘಟ್ಟ", Line: models.LinePurple, SequenceOrder: 1, IsTerminal: true, Zone: 3, Latitude: 12.9121, Longitude: 77.5055},
		{Code: "PL02", Name: "Kengeri", NameKannada: "ಕೆಂಗೇರಿ", Line: models.LinePurple, SequenceOrder: 2, Zone: 3, Latitude: 12.9136, Longitude: 77.5291},
		{Code: "PL03", Name: "Kengeri Bus Terminal", NameKannada: "ಕೆಂಗೇರಿ ಬಸ್ ಟರ್ಮಿನಲ್", Line: models.LinePurple, SequenceOrder: 3, Zone: 3, Latitude: 12.9144, Longitude: 77.5330},
		{Code: "PL04", Name: "Jnanabharathi", NameKannada: "ಜ್ಞಾನಭಾರತಿ", Line: models.LinePurple, SequenceOrder: 4, Zone: 3, Latitude: 12.9189, Longitude: 77.5411},
		{Code: "PL05", Name: "Pattanagere", NameKannada: "ಪಟ್ಟಣಗೆರೆ", Line: models.LinePurple, SequenceOrder: 5, Zone: 2, Latitude: 12.9213, Longitude: 77.5499},
		{Code: "PL06", Name: "Rajarajeshwari Nagar", NameKannada: "ರಾಜರಾಜೇಶ್ವರಿ ನಗರ", Line: models.LinePurple, SequenceOrder: 6, Zone: 2, Latitude: 12.9237, Longitude: 77.5588},
		{Code: "PL07", Name: "Nayandahalli", NameKannada: "ನಾಯಂಡಹಳ್ಳಿ", Line: models.LinePurple, SequenceOrder: 7, Zone: 2, Latitude: 12.9321, Longitude: 77.5560},
		{Code: "PL08", Name: "Mysuru Road", NameKannada: "ಮೈಸೂರು ರಸ್ತೆ", Line: models.LinePurple, SequenceOrder: 8, Zone: 2, Latitude: 12.9551, Longitude: 77.5384},
		{Code: "PL09", Name: "Attiguppe", NameKannada: "ಅತ್ತಿಗುಪ್ಪೆ", Line: models.LinePurple, SequenceOrder: 9, Zone: 2, Latitude: 12.9544, Longitude: 77.5490},
		{Code: "PL10", Name: "Vijayanagara", NameKannada: "ವಿಜಯನಗರ", Line: models.LinePurple, SequenceOrder: 10, Zone: 2, Latitude: 12.9673, Longitude: 77.5461},
		{Code: "PL11", Name: "Magadi Road", NameKannada: "ಮಾಗಡಿ ರಸ್ತೆ", Line: models.LinePurple, SequenceOrder: 11, Zone: 1, Latitude: 12.9726, Longitude: 77.5419},
		{Code: "PL12", Name: "City Railway Station", NameKannada: "ನಗರ ರೈಲ್ವೆ ನಿಲ್ದಾಣ", Line: models.LinePurple, SequenceOrder: 12, Zone: 1, Latitude: 12.9770, Longitude: 77.5726, Address: "KSR Bengaluru City Railway Station"},
		{Code: "PL13", Name: "Majestic", NameKannada: "ಮೆಜೆಸ್ಟಿಕ್", Line: models.LinePurple, SequenceOrder: 13, Zone: 1, IsInterchange: true, Latitude: 12.9769, Longitude: 77.5714, Address: "Kempegowda Bus Station, Bengaluru"},
		{Code: "PL14", Name: "Cubbon Park", NameKannada: "ಕಬ್ಬನ್ ಪಾರ್ಕ್", Line: models.LinePurple, SequenceOrder: 14, Zone: 1, Latitude: 12.9785, Longitude: 77.5946},
		{Code: "PL15", Name: "MG Road", NameKannada: "ಎಂಜಿ ರಸ್ತೆ", Line: models.LinePurple, SequenceOrder: 15, Zone: 1, IsInterchange: true, Latitude: 12.9756, Longitude: 77.6059, Address: "Mahatma Gandhi Road, Bengaluru"},
		{Code: "PL16", Name: "Trinity", NameKannada: "ಟ್ರಿನಿಟಿ", Line: models.LinePurple, SequenceOrder: 16, Zone: 1, Latitude: 12.9732, Longitude: 77.6174},
		{Code: "PL17", Name: "Halasuru", NameKannada: "ಹಳಸೂರು", Line: models.LinePurple, SequenceOrder: 17, Zone: 1, Latitude: 12.9740, Longitude: 77.6262},
		{Code: "PL18", Name: "Indiranagar", NameKannada: "ಇಂದಿರಾನಗರ", Line: models.LinePurple, SequenceOrder: 18, Zone: 1, Latitude: 12.9784, Longitude: 77.6408},
		{Code: "PL19", Name: "Swami Vivekananda Road", NameKannada: "ಸ್ವಾಮಿ ವಿವೇಕಾನಂದ ರಸ್ತೆ", Line: models.LinePurple, SequenceOrder: 19, Zone: 2, Latitude: 12.9839, Longitude: 77.6502},
		{Code: "PL20", Name: "Baiyappanahalli", NameKannada: "ಬೈಯ್ಯಪ್ಪನಹಳ್ಳಿ", Line: models.LinePurple, SequenceOrder: 20, Zone: 2, Latitude: 12.9954, Longitude: 77.6602},
		{Code: "PL21", Name: "Krishnarajapura", NameKannada: "ಕೃಷ್ಣರಾಜಪುರ", Line: models.LinePurple, SequenceOrder: 21, Zone: 2, Latitude: 13.0045, Longitude: 77.6702},
		{Code: "PL22", Name: "Benniganahalli", NameKannada: "ಬೆನ್ನಿಗಾನಹಳ್ಳಿ", Line: models.LinePurple, SequenceOrder: 22, Zone: 2, Latitude: 13.0048, Longitude: 77.6798},
		{Code: "PL23", Name: "Hoodi", NameKannada: "ಹೂಡಿ", Line: models.LinePurple, SequenceOrder: 23, Zone: 2, Latitude: 13.0060, Longitude: 77.6929},
		{Code: "PL24", Name: "Garudacharapalya", NameKannada: "ಗರುಡಾಚಾರ್ ಪಾಲ್ಯ", Line: models.LinePurple, SequenceOrder: 24, Zone: 2, Latitude: 13.0041, Longitude: 77.7025},
		{Code: "PL25", Name: "Singayyanapalya", NameKannada: "ಸಿಂಗಯ್ಯನಪಾಲ್ಯ", Line: models.LinePurple, SequenceOrder: 25, Zone: 3, Latitude: 13.0028, Longitude: 77.7103},
		{Code: "PL26", Name: "Hope Farm", NameKannada: "ಹೋಪ್ ಫಾರ್ಮ್", Line: models.LinePurple, SequenceOrder: 26, Zone: 3, Latitude: 12.9998, Longitude: 77.7180},
		{Code: "PL27", Name: "Kadugodi", NameKannada: "ಕಾಡುಗೋಡಿ", Line: models.LinePurple, SequenceOrder: 27, Zone: 3, Latitude: 12.9969, Longitude: 77.7280},
		{Code: "PL28", Name: "Whitefield (Kadugodi)", NameKannada: "ವೈಟ್‌ಫೀಲ್ಡ್ (ಕಾಡುಗೋಡಿ)", Line: models.LinePurple, SequenceOrder: 28, Zone: 3, IsTerminal: true, Latitude: 12.9958, Longitude: 77.7370},

		// ─── Green Line (North-South): Nagasandra ↔ Silk Institute ──────────
		{Code: "GL01", Name: "Nagasandra", NameKannada: "ನಾಗಸಂದ್ರ", Line: models.LineGreen, SequenceOrder: 1, IsTerminal: true, Zone: 3, Latitude: 13.0558, Longitude: 77.5128},
		{Code: "GL02", Name: "Dasarahalli", NameKannada: "ದಸರಹಳ್ಳಿ", Line: models.LineGreen, SequenceOrder: 2, Zone: 3, Latitude: 13.0477, Longitude: 77.5140},
		{Code: "GL03", Name: "Jalahalli", NameKannada: "ಜಾಲಹಳ್ಳಿ", Line: models.LineGreen, SequenceOrder: 3, Zone: 3, Latitude: 13.0382, Longitude: 77.5214},
		{Code: "GL04", Name: "Peenya Industry", NameKannada: "ಪೀಣ್ಯ ಕೈಗಾರಿಕೆ", Line: models.LineGreen, SequenceOrder: 4, Zone: 2, Latitude: 13.0271, Longitude: 77.5196},
		{Code: "GL05", Name: "Peenya", NameKannada: "ಪೀಣ್ಯ", Line: models.LineGreen, SequenceOrder: 5, Zone: 2, Latitude: 13.0268, Longitude: 77.5248},
		{Code: "GL06", Name: "Goraguntepalya", NameKannada: "ಗೊರಗುಂಟೆಪಾಲ್ಯ", Line: models.LineGreen, SequenceOrder: 6, Zone: 2, Latitude: 13.0172, Longitude: 77.5378},
		{Code: "GL07", Name: "Yeshwanthpur", NameKannada: "ಯಶವಂತಪುರ", Line: models.LineGreen, SequenceOrder: 7, Zone: 2, Latitude: 13.0218, Longitude: 77.5404},
		{Code: "GL08", Name: "Sandal Soap Factory", NameKannada: "ಸ್ಯಾಂಡಲ್ ಸೋಪ್ ಕಾರ್ಖಾನೆ", Line: models.LineGreen, SequenceOrder: 8, Zone: 2, Latitude: 13.0147, Longitude: 77.5523},
		{Code: "GL09", Name: "Mahalakshmi", NameKannada: "ಮಹಾಲಕ್ಷ್ಮಿ", Line: models.LineGreen, SequenceOrder: 9, Zone: 1, Latitude: 12.9985, Longitude: 77.5620},
		{Code: "GL10", Name: "Rajajinagar", NameKannada: "ರಾಜಾಜಿನಗರ", Line: models.LineGreen, SequenceOrder: 10, Zone: 1, Latitude: 12.9961, Longitude: 77.5570},
		{Code: "GL11", Name: "Kuvempu Road", NameKannada: "ಕುವೆಂಪು ರಸ್ತೆ", Line: models.LineGreen, SequenceOrder: 11, Zone: 1, Latitude: 12.9934, Longitude: 77.5597},
		{Code: "GL12", Name: "Srirampura", NameKannada: "ಶ್ರೀರಾಮಪುರ", Line: models.LineGreen, SequenceOrder: 12, Zone: 1, Latitude: 12.9890, Longitude: 77.5611},
		{Code: "GL13", Name: "Majestic", NameKannada: "ಮೆಜೆಸ್ಟಿಕ್", Line: models.LineGreen, SequenceOrder: 13, Zone: 1, IsInterchange: true, Latitude: 12.9769, Longitude: 77.5714, Address: "Kempegowda Bus Station, Bengaluru"},
		{Code: "GL14", Name: "Chickpete", NameKannada: "ಚಿಕ್ಕಪೇಟೆ", Line: models.LineGreen, SequenceOrder: 14, Zone: 1, Latitude: 12.9657, Longitude: 77.5750},
		{Code: "GL15", Name: "KR Market", NameKannada: "ಕೆಆರ್ ಮಾರ್ಕೆಟ್", Line: models.LineGreen, SequenceOrder: 15, Zone: 1, Latitude: 12.9617, Longitude: 77.5763},
		{Code: "GL16", Name: "National College", NameKannada: "ನ್ಯಾಷನಲ್ ಕಾಲೇಜ್", Line: models.LineGreen, SequenceOrder: 16, Zone: 1, Latitude: 12.9574, Longitude: 77.5826},
		{Code: "GL17", Name: "Lalbagh", NameKannada: "ಲಾಲ್‌ಬಾಗ್", Line: models.LineGreen, SequenceOrder: 17, Zone: 1, Latitude: 12.9502, Longitude: 77.5838},
		{Code: "GL18", Name: "South End Circle", NameKannada: "ಸೌತ್ ಎಂಡ್ ಸರ್ಕಲ್", Line: models.LineGreen, SequenceOrder: 18, Zone: 1, Latitude: 12.9426, Longitude: 77.5863},
		{Code: "GL19", Name: "Jayanagar", NameKannada: "ಜಯನಗರ", Line: models.LineGreen, SequenceOrder: 19, Zone: 2, Latitude: 12.9282, Longitude: 77.5857},
		{Code: "GL20", Name: "Rashtreeya Vidyalaya Road", NameKannada: "ರಾಷ್ಟ್ರೀಯ ವಿದ್ಯಾಲಯ ರಸ್ತೆ", Line: models.LineGreen, SequenceOrder: 20, Zone: 2, Latitude: 12.9225, Longitude: 77.5882},
		{Code: "GL21", Name: "Banashankari", NameKannada: "ಬನಶಂಕರಿ", Line: models.LineGreen, SequenceOrder: 21, Zone: 2, Latitude: 12.9234, Longitude: 77.5629},
		{Code: "GL22", Name: "JP Nagar", NameKannada: "ಜೆಪಿ ನಗರ", Line: models.LineGreen, SequenceOrder: 22, Zone: 2, Latitude: 12.9087, Longitude: 77.5837},
		{Code: "GL23", Name: "Yelachenahalli", NameKannada: "ಯೆಲಚೇನಹಳ್ಳಿ", Line: models.LineGreen, SequenceOrder: 23, Zone: 2, Latitude: 12.8970, Longitude: 77.5838},
		{Code: "GL24", Name: "Konanakunte Cross", NameKannada: "ಕೊನನಕುಂಟೆ ಕ್ರಾಸ್", Line: models.LineGreen, SequenceOrder: 24, Zone: 2, Latitude: 12.8907, Longitude: 77.5729},
		{Code: "GL25", Name: "Doddakallasandra", NameKannada: "ದೊಡ್ಡಕಲ್ಲಸಂದ್ರ", Line: models.LineGreen, SequenceOrder: 25, Zone: 3, Latitude: 12.8813, Longitude: 77.5608},
		{Code: "GL26", Name: "Vajrahalli", NameKannada: "ವಜ್ರಹಳ್ಳಿ", Line: models.LineGreen, SequenceOrder: 26, Zone: 3, Latitude: 12.8736, Longitude: 77.5560},
		{Code: "GL27", Name: "Thalaghattapura", NameKannada: "ತಳಘಟ್ಟಪುರ", Line: models.LineGreen, SequenceOrder: 27, Zone: 3, Latitude: 12.8634, Longitude: 77.5483},
		{Code: "GL28", Name: "Silk Institute", NameKannada: "ರೇಷ್ಮೆ ಸಂಸ್ಥೆ", Line: models.LineGreen, SequenceOrder: 28, Zone: 3, IsTerminal: true, Latitude: 12.8536, Longitude: 77.5397},
	}

	for i := range stations {
		stations[i].IsActive = true
	}

	result := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "name_kannada", "sequence_order", "is_terminal", "is_interchange", "zone", "latitude", "longitude", "is_active", "updated_at"}),
	}).Create(&stations)

	if result.Error != nil {
		return fmt.Errorf("seed stations: %w", result.Error)
	}

	log.Printf("Seeded %d stations", len(stations))
	return nil
}

func seedFareRules(db *gorm.DB) error {
	rules := []models.FareRule{
		{MinStations: 0, MaxStations: 2, Fare: 10, Description: "0–2 stations (Zone A)"},
		{MinStations: 3, MaxStations: 5, Fare: 20, Description: "3–5 stations (Zone B)"},
		{MinStations: 6, MaxStations: 8, Fare: 30, Description: "6–8 stations (Zone C)"},
		{MinStations: 9, MaxStations: 12, Fare: 40, Description: "9–12 stations (Zone D)"},
		{MinStations: 13, MaxStations: 18, Fare: 50, Description: "13–18 stations (Zone E)"},
		{MinStations: 19, MaxStations: 999, Fare: 60, Description: "19+ stations (Zone F – end to end)"},
	}

	if err := db.Where("1=1").Delete(&models.FareRule{}).Error; err != nil {
		return err
	}
	if err := db.Create(&rules).Error; err != nil {
		return fmt.Errorf("seed fare rules: %w", err)
	}

	log.Printf("Seeded %d fare rules", len(rules))
	return nil
}

func seedTrains(db *gorm.DB) error {
	trains := []models.Train{
		{TrainNumber: "BMRC-PL-001", Line: models.LinePurple, Capacity: 975, Coaches: 6, IsActive: true},
		{TrainNumber: "BMRC-PL-002", Line: models.LinePurple, Capacity: 975, Coaches: 6, IsActive: true},
		{TrainNumber: "BMRC-PL-003", Line: models.LinePurple, Capacity: 975, Coaches: 6, IsActive: true},
		{TrainNumber: "BMRC-PL-004", Line: models.LinePurple, Capacity: 975, Coaches: 6, IsActive: true},
		{TrainNumber: "BMRC-GL-001", Line: models.LineGreen, Capacity: 975, Coaches: 6, IsActive: true},
		{TrainNumber: "BMRC-GL-002", Line: models.LineGreen, Capacity: 975, Coaches: 6, IsActive: true},
		{TrainNumber: "BMRC-GL-003", Line: models.LineGreen, Capacity: 975, Coaches: 6, IsActive: true},
		{TrainNumber: "BMRC-GL-004", Line: models.LineGreen, Capacity: 975, Coaches: 6, IsActive: true},
	}

	for _, t := range trains {
		existing := &models.Train{}
		result := db.Where("train_number = ?", t.TrainNumber).First(existing)
		if result.Error != nil {
			if err := db.Create(&t).Error; err != nil {
				return fmt.Errorf("seed train %s: %w", t.TrainNumber, err)
			}
		}
	}

	log.Printf("Seeded %d trains", len(trains))
	return nil
}

func seedAdminUser(db *gorm.DB) error {
	admin := &models.User{}
	result := db.Where("email = ?", "admin@bengalurumetro.in").First(admin)
	if result.Error == nil {
		log.Println("Admin user already exists, skipping")
		return nil
	}

	admin = &models.User{
		Name:     "BMRC Admin",
		Email:    "admin@bengalurumetro.in",
		Phone:    "9999999999",
		Role:     models.RoleAdmin,
		IsActive: true,
	}

	if err := admin.SetPassword("Admin@BMRC2024"); err != nil {
		return err
	}

	if err := db.Create(admin).Error; err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}

	log.Printf("Admin user created: %s", admin.Email)

	// Create a sample station manager
	manager := &models.User{
		Name:     "Majestic Station Manager",
		Email:    "manager.majestic@bengalurumetro.in",
		Phone:    "9888888888",
		Role:     models.RoleStationManager,
		IsActive: true,
	}
	if err := manager.SetPassword("Manager@BMRC2024"); err != nil {
		return err
	}
	_ = db.Where("email = ?", manager.Email).FirstOrCreate(manager).Error
	log.Printf("Station manager created: %s", manager.Email)

	return nil
}

func seedSampleSchedules(db *gorm.DB) error {
	// Find some key stations for schedule generation
	var majesticPurple, mgRoad, indiranagar, whitefield models.Station
	var majesticGreen, krMarket, jayanagar, silkInstitute models.Station

	db.Where("code = ?", "PL13").First(&majesticPurple)
	db.Where("code = ?", "PL15").First(&mgRoad)
	db.Where("code = ?", "PL18").First(&indiranagar)
	db.Where("code = ?", "PL28").First(&whitefield)

	db.Where("code = ?", "GL13").First(&majesticGreen)
	db.Where("code = ?", "GL15").First(&krMarket)
	db.Where("code = ?", "GL19").First(&jayanagar)
	db.Where("code = ?", "GL28").First(&silkInstitute)

	var purpleTrain, greenTrain models.Train
	db.Where("train_number = ?", "BMRC-PL-001").First(&purpleTrain)
	db.Where("train_number = ?", "BMRC-GL-001").First(&greenTrain)

	if purpleTrain.ID.String() == "00000000-0000-0000-0000-000000000000" ||
		greenTrain.ID.String() == "00000000-0000-0000-0000-000000000000" {
		log.Println("Trains not found, skipping schedule seed")
		return nil
	}

	ist, _ := time.LoadLocation("Asia/Kolkata")
	today := time.Now().In(ist)
	baseDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, ist)

	schedules := []models.TrainSchedule{}

	// Purple Line schedules: Majestic → Whitefield (every 15 min, 6AM–10PM)
	if majesticPurple.ID.String() != "00000000-0000-0000-0000-000000000000" &&
		whitefield.ID.String() != "00000000-0000-0000-0000-000000000000" {
		for hour := 6; hour < 22; hour++ {
			for min := 0; min < 60; min += 15 {
				dep := baseDate.Add(time.Duration(hour)*time.Hour + time.Duration(min)*time.Minute)
				arr := dep.Add(45 * time.Minute) // ~45 min Majestic to Whitefield
				schedules = append(schedules, models.TrainSchedule{
					TrainID:         purpleTrain.ID.String(),
					SourceStationID: majesticPurple.ID.String(),
					DestStationID:   whitefield.ID.String(),
					DepartureTime:   dep.UTC(),
					ArrivalTime:     arr.UTC(),
					Status:          models.TrainOnTime,
					AvailableSeats:  975,
					Platform:        "1",
				})
			}
		}
	}

	// Purple Line: Majestic → MG Road (short hop)
	if majesticPurple.ID.String() != "00000000-0000-0000-0000-000000000000" &&
		mgRoad.ID.String() != "00000000-0000-0000-0000-000000000000" {
		for hour := 6; hour < 22; hour++ {
			for min := 0; min < 60; min += 15 {
				dep := baseDate.Add(time.Duration(hour)*time.Hour + time.Duration(min)*time.Minute)
				arr := dep.Add(5 * time.Minute)
				schedules = append(schedules, models.TrainSchedule{
					TrainID:         purpleTrain.ID.String(),
					SourceStationID: majesticPurple.ID.String(),
					DestStationID:   mgRoad.ID.String(),
					DepartureTime:   dep.UTC(),
					ArrivalTime:     arr.UTC(),
					Status:          models.TrainOnTime,
					AvailableSeats:  975,
					Platform:        "1",
				})
			}
		}
	}

	// Green Line: Majestic → Silk Institute
	if majesticGreen.ID.String() != "00000000-0000-0000-0000-000000000000" &&
		silkInstitute.ID.String() != "00000000-0000-0000-0000-000000000000" {
		for hour := 6; hour < 22; hour++ {
			for min := 0; min < 60; min += 15 {
				dep := baseDate.Add(time.Duration(hour)*time.Hour + time.Duration(min)*time.Minute)
				arr := dep.Add(40 * time.Minute)
				schedules = append(schedules, models.TrainSchedule{
					TrainID:         greenTrain.ID.String(),
					SourceStationID: majesticGreen.ID.String(),
					DestStationID:   silkInstitute.ID.String(),
					DepartureTime:   dep.UTC(),
					ArrivalTime:     arr.UTC(),
					Status:          models.TrainOnTime,
					AvailableSeats:  975,
					Platform:        "2",
				})
			}
		}
	}

	// Green Line: KR Market → Jayanagar
	if krMarket.ID.String() != "00000000-0000-0000-0000-000000000000" &&
		jayanagar.ID.String() != "00000000-0000-0000-0000-000000000000" {
		for hour := 7; hour < 21; hour++ {
			for min := 0; min < 60; min += 20 {
				dep := baseDate.Add(time.Duration(hour)*time.Hour + time.Duration(min)*time.Minute)
				arr := dep.Add(10 * time.Minute)
				schedules = append(schedules, models.TrainSchedule{
					TrainID:         greenTrain.ID.String(),
					SourceStationID: krMarket.ID.String(),
					DestStationID:   jayanagar.ID.String(),
					DepartureTime:   dep.UTC(),
					ArrivalTime:     arr.UTC(),
					Status:          models.TrainOnTime,
					AvailableSeats:  975,
					Platform:        "2",
				})
			}
		}
	}

	if len(schedules) > 0 {
		// Delete old sample schedules for today to avoid duplicates
		db.Where("departure_time >= ? AND departure_time < ?",
			baseDate.UTC(),
			baseDate.Add(24*time.Hour).UTC(),
		).Delete(&models.TrainSchedule{})

		if err := db.CreateInBatches(&schedules, 100).Error; err != nil {
			return fmt.Errorf("seed schedules: %w", err)
		}
		log.Printf("Seeded %d schedules", len(schedules))
	}

	return nil
}
