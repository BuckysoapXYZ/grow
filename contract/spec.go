package contract

import (
	"time"
)

// Primitive Types
type Active bool
type Amount float64
type FarmAnimalID int32
type BedID int32
type BedLength int32
type BedMetres float64
type BedRotationID int32
type DemandID int32
type FarmSiteID int32
type ForecastID int32
type ForecastDate time.Time
type RotationOrder int16
type BedWidth int32
type Breed string
type ChoreID int32
type CropFamilyID int32
type CropID int32
type CropPlanID int32
type DaysToMaturity int16
type Description string
type PantryDonationID int32
type Email string
type EquipmentID int32
type EventDate time.Time
type EventID int32
type EventType string
type ExpirationDate time.Time
type FirstFrostDate time.Time
type FrostHardy bool
type FarmID int32
type FirstName string
type HarvestDate time.Time
type HarvestFarmVarietyID int32
type HarvestID int32
type HarvestWindow int16
type HarvestWeekID int32
type DonationMonthID int32
type GardenPosition float64
type HasBedConflict bool
type InRowSpacing int16
type Latitude float64
type Longitude float64
type MarketOutletID int32
type PricePerKg float64
type Origin string
type LotNumber string
type KgPerBedMetre float64
type IsComplete bool
type ISOYear int16
type ISOWeek int16
type LastName string
type LastUpdate time.Time
type Location string
type Month int16
type MemberID int32
type DaysInTray int16
type Orientation float64
type PlantCount float64
type Name string
type Notes string
type PartsRatio float64
type Password string
type Quantity int32
type PlanMargin float64
type PlannedCropID int32
type RatioSystem bool
type RecipeID int32
type RecipeIngredientID int32
type RegionalWindowID int32
type VarietyBenchmarkID int32
type RowCount int16
type SoilWorkID int32
type SoilWorkType string
type SeedExchangeID int32
type SeedInventoryID int32
type SuccessionID int32
type TaskID int32
type TaskKind string
type WorkOrderKey string
type Temperature float64
type RainMillimetres float64
type YieldKgPerBedMetre float64
type RowsPerBed int16
type DemandYear int16
type SeedingDate time.Time
type SeedingID int32
type SeedingWeekID int32
type SuccessionGroupID int32
type SuccessionNumber int16
type SeedsPerCell int16
type Spacing int16
type StructureID int32
type StructureType string
type Species string
type SoilAmount float64
type SoilUnit string
type BestSowingWeek int16
type FirstHarvestWeek int16
type LastHarvestWeek int16
type TargetDate time.Time
type Title string
type TransplantDate time.Time
type TransplantID int32
type TraySize int16
type TraysTarget float64
type Username string
type VarietyID int32
type SeedVendorID int32
type Weight float64
type IntervalDays int16
type SowMethod string
type LastFrostDate time.Time
type WinterHarvest bool
type SeasonExtension bool
type Year int16
type AllyID int32
type AllyPreparationID int32
type AllyTermID int32
type SeasonalWindowID int32
type HerbTermID int32
type Slug string
type CommonName string
type LatinName string
type PlantFamily string
type PartsUsed string
type Kind string
type OriginSummary string
type EnergeticsSummary string
type HarvestTiming string
type UsesSummary string
type Habitat string
type SafetyNotes string
type SourceCitation string
type TermCategory string
type Definition string
type Emphasis string
type PreparationType string
type Instructions string
type Activity string
type StartWeek int16
type PeakWeek int16
type EndWeek int16
type Abundance float64

type NurseryTrays int32
type RowCoverMetres float64
type CompostKg float64
type ResetBufferDays int16
type WeeklyHours float64
type SkillLevel string
type MinRotationYears int16
type DemandPurpose string
type BedShortfall float64
type SeedsNeeded float64
type SeedShortfall float64
type NurseryShortfall float64
type ConflictReason string
type WorkGroup string
type EstHours float64
type Headcount float64
type WhyNote string
type HowTo string

type Spec interface {
	// Member @ui: sidebar_icon="people"
	Member() Member
	// Farm @ui: sidebar_icon="geo-alt"
	Farm() Farm
	// FarmAnimal @ui: sidebar_icon="piggy-bank"
	FarmAnimal() FarmAnimal
	// Bed @ui: sidebar_icon="grid-3x3-gap"
	Bed() Bed
	// BedRotation @ui: sidebar_icon="arrow-repeat"
	BedRotation() BedRotation
	// GrowingStructure @ui: sidebar_icon="house"
	GrowingStructure() GrowingStructure
	// SoilWork @ui: sidebar_icon="flower2"
	SoilWork() SoilWork
	// SeedVendor @ui: sidebar_icon="shop"
	SeedVendor() SeedVendor
	// CropFamily @ui: sidebar_icon="collection"
	CropFamily() CropFamily
	// Crop @ui: sidebar_icon="flower1"
	Crop() Crop
	// Variety @ui: sidebar_icon="tags"
	Variety() Variety
	// MarketOutlet @ui: sidebar_icon="shop-window"
	MarketOutlet() MarketOutlet
	// Demand @ui: sidebar_icon="graph-up-arrow"
	Demand() Demand
	// Forecast @ui: sidebar_icon="cloud-sun"
	Forecast() Forecast
	// SeedInventory @ui: sidebar_icon="box-seam"
	SeedInventory() SeedInventory
	// CropPlan @ui: sidebar_icon="calendar2-check"
	CropPlan() CropPlan
	// Seeding @ui: sidebar_icon="droplet"
	Seeding() Seeding
	// Transplant @ui: sidebar_icon="arrows-move"
	Transplant() Transplant
	// Harvest @ui: sidebar_icon="basket2"
	Harvest() Harvest
	// HarvestWeek @ui: sidebar_icon="calendar-week"
	HarvestWeek() HarvestWeek
	// HarvestFarmVariety @ui: sidebar_icon="bar-chart-line"
	HarvestFarmVariety() HarvestFarmVariety
	// SeedingWeek @ui: sidebar_icon="calendar-plus"
	SeedingWeek() SeedingWeek
	// DonationMonth @ui: sidebar_icon="gift"
	DonationMonth() DonationMonth
	// RegionalWindow @ui: sidebar_icon="globe"
	RegionalWindow() RegionalWindow
	// VarietyBenchmark @ui: sidebar_icon="bar-chart-line"
	VarietyBenchmark() VarietyBenchmark
	// Equipment @ui: sidebar_icon="tools"
	Equipment() Equipment
	// Chore @ui: sidebar_icon="clipboard2-check"
	Chore() Chore
	// Succession @ui: sidebar_icon="calendar-range"
	Succession() Succession
	// Task @ui: sidebar_icon="list-task"
	Task() Task
	// FarmSite @ui: sidebar_icon="geo-alt"
	FarmSite() FarmSite
	// PlannedCrop @ui: sidebar_icon="map"
	PlannedCrop() PlannedCrop
	// Event @ui: sidebar_icon="calendar-event"
	Event() Event
	// SeedExchange @ui: sidebar_icon="arrow-left-right"
	SeedExchange() SeedExchange
	// Recipe @ui: sidebar_icon="journal-text"
	Recipe() Recipe
	// RecipeIngredient @ui: sidebar_icon="list-ul"
	RecipeIngredient() RecipeIngredient
	// PantryDonation @ui: sidebar_icon="gift"
	PantryDonation() PantryDonation
	// Ally @ui: sidebar_icon="flower3"
	Ally() Ally
	// HerbTerm @ui: sidebar_icon="book"
	HerbTerm() HerbTerm
	// AllyTerm @ui: sidebar_icon="tags"
	AllyTerm() AllyTerm
	// AllyPreparation @ui: sidebar_icon="journal-text"
	AllyPreparation() AllyPreparation
	// SeasonalWindow @ui: sidebar_icon="calendar-week"
	SeasonalWindow() SeasonalWindow
}

type Member interface {
	// MemberID @ui: column_name="ID"
	// MemberID @xyz: private
	MemberID() MemberID
	// FirstName @xyz: private
	FirstName() FirstName
	// LastName @xyz: private
	LastName() LastName
	// Email @xyz: private
	Email() Email
	// Username @xyz: private
	Username() Username
	// Password @xyz: private
	Password() Password
	// Active @xyz: private
	Active() Active
	FarmID() FarmID
	SkillLevel() SkillLevel
	WeeklyHours() WeeklyHours
	// LastUpdate @ui: column_format="timestamp_ms"
	// LastUpdate @xyz: private
	LastUpdate() LastUpdate
}

type Farm interface {
	// FarmID @ui: column_name="ID"
	FarmID() FarmID
	MemberID() MemberID
	Name() Name
	Location() Location
	Latitude() Latitude
	Longitude() Longitude
	PlanMargin() PlanMargin
	NurseryTrays() NurseryTrays
	RowCoverMetres() RowCoverMetres
	CompostKg() CompostKg
	ResetBufferDays() ResetBufferDays
	// FirstFrostDate @ui: column_format="timestamp_ms"
	FirstFrostDate() FirstFrostDate
	// LastFrostDate @ui: column_format="timestamp_ms"
	LastFrostDate() LastFrostDate
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Member(target Member) Member
}

type FarmAnimal interface {
	// FarmAnimalID @ui: column_name="ID"
	FarmAnimalID() FarmAnimalID
	FarmID() FarmID
	Name() Name
	Species() Species
	Breed() Breed
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Farm(target Farm) Farm
}

type Bed interface {
	// BedID @ui: column_name="ID"
	BedID() BedID
	FarmID() FarmID
	Name() Name
	// BedLength and BedWidth are metres, measured across the cultivated bed.
	BedLength() BedLength
	BedWidth() BedWidth
	PositionX() GardenPosition
	PositionY() GardenPosition
	Orientation() Orientation
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Farm(target Farm) Farm
}

type BedRotation interface {
	// BedRotationID @ui: column_name="ID"
	BedRotationID() BedRotationID
	BedID() BedID
	CropFamilyID() CropFamilyID
	Year() Year
	RotationOrder() RotationOrder
	Notes() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Bed(target Bed) Bed
	CropFamily(target CropFamily) CropFamily
}

type GrowingStructure interface {
	// StructureID @ui: column_name="ID"
	StructureID() StructureID
	FarmID() FarmID
	BedID() BedID
	Name() Name
	StructureType() StructureType
	Length() BedLength
	Width() BedWidth
	// BuiltOn @ui: column_format="timestamp_ms"
	BuiltOn() EventDate
	Notes() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Farm(target Farm) Farm
	Bed(target Bed) Bed
}

type SoilWork interface {
	// SoilWorkID @ui: column_name="ID"
	SoilWorkID() SoilWorkID
	FarmID() FarmID
	BedID() BedID
	WorkType() SoilWorkType
	Material() Name
	Amount() SoilAmount
	Unit() SoilUnit
	// WorkDate @ui: column_format="timestamp_ms"
	WorkDate() EventDate
	Notes() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Farm(target Farm) Farm
	Bed(target Bed) Bed
}

// SeedVendor @xyz: mesh="shared"
type SeedVendor interface {
	// SeedVendorID @ui: column_name="ID"
	SeedVendorID() SeedVendorID
	Name() Name
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

// CropFamily @xyz: mesh="shared"
type CropFamily interface {
	// CropFamilyID @ui: column_name="ID"
	CropFamilyID() CropFamilyID
	Name() Name
	MinRotationYears() MinRotationYears
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

// Crop @xyz: mesh="shared"
type Crop interface {
	// CropID @ui: column_name="ID"
	CropID() CropID
	CropFamilyID() CropFamilyID
	Name() Name
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	CropFamily(target CropFamily) CropFamily
}

// Variety @xyz: mesh="shared"
type Variety interface {
	// VarietyID @ui: column_name="ID"
	VarietyID() VarietyID
	CropID() CropID
	SeedVendorID() SeedVendorID
	Name() Name
	DaysToMaturity() DaysToMaturity
	DaysInTray() DaysInTray
	HarvestWindow() HarvestWindow
	YieldKgPerBedMetre() YieldKgPerBedMetre
	RowsPerBed() RowsPerBed
	InRowSpacing() InRowSpacing
	FrostHardy() FrostHardy
	WinterHardy() WinterHarvest
	SowMethod() SowMethod
	TraySize() TraySize
	SeedsPerCell() SeedsPerCell
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Crop(target Crop) Crop
	SeedVendor(target SeedVendor) SeedVendor
}

type SeedInventory interface {
	// SeedInventoryID @ui: column_name="ID"
	SeedInventoryID() SeedInventoryID
	VarietyID() VarietyID
	LotNumber() LotNumber
	Quantity() Quantity
	// ExpirationDate @ui: column_format="timestamp_ms"
	ExpirationDate() *ExpirationDate
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Variety(target Variety) Variety
}

type CropPlan interface {
	// CropPlanID @ui: column_name="ID"
	CropPlanID() CropPlanID
	FarmID() FarmID
	Year() Year
	Name() Name
	WinterHarvest() WinterHarvest
	SeasonExtension() SeasonExtension
	Notes() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Farm(target Farm) Farm
}

type Seeding interface {
	// SeedingID @ui: column_name="ID"
	SeedingID() SeedingID
	CropPlanID() CropPlanID
	VarietyID() VarietyID
	// SeedingDate @ui: column_format="timestamp_ms"
	SeedingDate() SeedingDate
	TraySize() TraySize
	SeedsPerCell() SeedsPerCell
	TraysTarget() TraysTarget
	SuccessionGroupID() SuccessionGroupID
	SuccessionNumber() SuccessionNumber
	IntervalDays() IntervalDays
	SowMethod() SowMethod
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	CropPlan(target CropPlan) CropPlan
	Variety(target Variety) Variety
}

type Transplant interface {
	// TransplantID @ui: column_name="ID"
	TransplantID() TransplantID
	SeedingID() SeedingID
	BedID() BedID
	// TransplantDate @ui: column_format="timestamp_ms"
	TransplantDate() TransplantDate
	Spacing() Spacing
	RowCount() RowCount
	Notes() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Seeding(target Seeding) Seeding
	Bed(target Bed) Bed
}

type Harvest interface {
	// HarvestID @ui: column_name="ID"
	HarvestID() HarvestID
	TransplantID() TransplantID
	// HarvestDate @ui: column_format="timestamp_ms"
	HarvestDate() HarvestDate
	Weight() Weight
	Quantity() Quantity
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Transplant(target Transplant) Transplant
}

type Equipment interface {
	// EquipmentID @ui: column_name="ID"
	EquipmentID() EquipmentID
	FarmID() FarmID
	Name() Name
	Description() Description
	Quantity() Quantity
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Farm(target Farm) Farm
}

type Chore interface {
	// ChoreID @ui: column_name="ID"
	ChoreID() ChoreID
	FarmID() FarmID
	MemberID() MemberID
	Title() Title
	Description() Description
	TaskKey() WorkOrderKey
	// TargetDate @ui: column_format="timestamp_ms"
	TargetDate() TargetDate
	IsComplete() IsComplete
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Farm(target Farm) Farm
	Member(target Member) Member
}

type Event interface {
	// EventID @ui: column_name="ID"
	EventID() EventID
	FarmID() FarmID
	Name() Name
	EventType() EventType
	// EventDate @ui: column_format="timestamp_ms"
	EventDate() EventDate
	Location() Location
	Description() Description
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Farm(target Farm) Farm
}

// SeedExchange @xyz: mesh="shared"
type SeedExchange interface {
	// SeedExchangeID @ui: column_name="ID"
	SeedExchangeID() SeedExchangeID
	// OfferDate @ui: column_format="timestamp_ms"
	OfferDate() EventDate
	VarietyID() VarietyID
	Quantity() Quantity
	Notes() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Variety(target Variety) Variety
}

// Recipe @xyz: mesh="shared"
type Recipe interface {
	// RecipeID @ui: column_name="ID"
	RecipeID() RecipeID
	Name() Name
	Description() Description
	RatioSystem() RatioSystem
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Ingredients(target RecipeIngredient, via RecipeIngredient) []RecipeIngredient
}

// RecipeIngredient @xyz: mesh="shared"
type RecipeIngredient interface {
	// RecipeIngredientID @ui: column_name="ID"
	RecipeIngredientID() RecipeIngredientID
	RecipeID() RecipeID
	CropID() CropID
	PartsRatio() PartsRatio
	Notes() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Recipe(target Recipe) Recipe
	Crop(target Crop) Crop
}

type PantryDonation interface {
	// PantryDonationID @ui: column_name="ID"
	PantryDonationID() PantryDonationID
	HarvestID() HarvestID
	Name() Name
	// EventDate @ui: column_format="timestamp_ms"
	EventDate() EventDate
	Weight() Weight
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Harvest(target Harvest) Harvest
}

// Ally @xyz: mesh="shared"
type Ally interface {
	// AllyID @ui: column_name="ID"
	AllyID() AllyID
	Slug() Slug
	CommonName() CommonName
	LatinName() LatinName
	PlantFamily() PlantFamily
	PartsUsed() PartsUsed
	Kind() Kind
	OriginSummary() OriginSummary
	EnergeticsSummary() EnergeticsSummary
	HarvestTiming() HarvestTiming
	UsesSummary() UsesSummary
	Habitat() Habitat
	SafetyNotes() SafetyNotes
	SourceCitation() SourceCitation
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Terms(target AllyTerm, via AllyTerm) []AllyTerm
	Preparations(target AllyPreparation, via AllyPreparation) []AllyPreparation
	SeasonalWindows(target SeasonalWindow, via SeasonalWindow) []SeasonalWindow
}

// HerbTerm @xyz: mesh="shared"
type HerbTerm interface {
	// HerbTermID @ui: column_name="ID"
	HerbTermID() HerbTermID
	Slug() Slug
	Name() Name
	Category() TermCategory
	Definition() Definition
	SourceCitation() SourceCitation
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Allies(target AllyTerm, via AllyTerm) []AllyTerm
}

// AllyTerm @xyz: mesh="shared"
type AllyTerm interface {
	// AllyTermID @ui: column_name="ID"
	AllyTermID() AllyTermID
	AllyID() AllyID
	HerbTermID() HerbTermID
	Emphasis() Emphasis
	Notes() Notes
	SourceCitation() SourceCitation
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Ally(target Ally) Ally
	HerbTerm(target HerbTerm) HerbTerm
}

// AllyPreparation @xyz: mesh="shared"
type AllyPreparation interface {
	// AllyPreparationID @ui: column_name="ID"
	AllyPreparationID() AllyPreparationID
	AllyID() AllyID
	PreparationType() PreparationType
	Title() Title
	Instructions() Instructions
	SourceCitation() SourceCitation
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Ally(target Ally) Ally
}

// SeasonalWindow @xyz: mesh="shared"
type SeasonalWindow interface {
	// SeasonalWindowID @ui: column_name="ID"
	SeasonalWindowID() SeasonalWindowID
	AllyID() AllyID
	Activity() Activity
	StartWeek() StartWeek
	PeakWeek() PeakWeek
	EndWeek() EndWeek
	Abundance() Abundance
	Notes() Notes
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Ally(target Ally) Ally
}

type MarketOutlet interface {
	// MarketOutletID @ui: column_name="ID"
	MarketOutletID() MarketOutletID
	Name() Name
	Location() Location
	Active() Active
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

type Demand interface {
	// DemandID @ui: column_name="ID"
	DemandID() DemandID
	FarmID() FarmID
	MarketOutletID() MarketOutletID
	VarietyID() VarietyID
	Year() Year
	StartWeek() ISOWeek
	EndWeek() ISOWeek
	WeeklyKg() Weight
	Purpose() DemandPurpose
	PricePerKg() PricePerKg
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	MarketOutlet(target MarketOutlet) MarketOutlet
	Variety(target Variety) Variety
}

type Forecast interface {
	// ForecastID @ui: column_name="ID"
	ForecastID() ForecastID
	FarmID() FarmID
	// ForecastDate @ui: column_format="timestamp_ms"
	ForecastDate() ForecastDate
	MinimumCelsius() Temperature
	MaximumCelsius() Temperature
	RainMillimetres() RainMillimetres
	Summary() Description
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Farm(target Farm) Farm
}

// Succession @xyz: storage="service", rows="SuccessionRows"
type Succession interface {
	// SuccessionID @ui: column_name="ID"
	SuccessionID() SuccessionID
	DemandID() DemandID
	FarmID() FarmID
	BedID() BedID
	CropID() CropID
	VarietyID() VarietyID
	SuccessionNumber() SuccessionNumber
	// SowDate @ui: column_format="timestamp_ms"
	SowDate() SeedingDate
	// TransplantDate @ui: column_format="timestamp_ms"
	TransplantDate() TransplantDate
	// FirstHarvestDate @ui: column_format="timestamp_ms"
	FirstHarvestDate() TargetDate
	// LastHarvestDate @ui: column_format="timestamp_ms"
	LastHarvestDate() TargetDate
	BedMetres() BedMetres
	PlantCount() PlantCount
	TrayCount() TraysTarget
	ExpectedWeeklyKg() Weight
	ExpectedRevenue() Amount
	CropName() Name
	VarietyName() Name
	BedName() Name
	CropFamilyID() CropFamilyID
	SowMethod() SowMethod
	Purpose() DemandPurpose
	RowsPerBed() RowsPerBed
	InRowSpacing() InRowSpacing
	BedClearDate() TargetDate
	SeedsNeeded() SeedsNeeded
	SeedShortfall() SeedShortfall
	NurseryShortfall() NurseryShortfall
	CompostShortfall() CompostKg
	RowCoverShortfall() RowCoverMetres
	BedShortfall() BedShortfall
	DateOverlap() HasBedConflict
	RotationConflict() HasBedConflict
	PersephoneHold() WinterHarvest
	ConflictReason() ConflictReason
	RequiredCompostKg() CompostKg
	RequiredRowCoverMetres() RowCoverMetres
	Covered() SeasonExtension
	PersephoneWindow() WinterHarvest
	RemoveCover() SeasonExtension
	// RemoveCoverDate @ui: column_format="timestamp_ms"
	RemoveCoverDate() TargetDate
	HasBedConflict() HasBedConflict
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

// Task @xyz: storage="service", rows="TaskRows"
type Task interface {
	// TaskID @ui: column_name="ID"
	TaskID() TaskID
	TaskKey() WorkOrderKey
	FarmID() FarmID
	// TargetDate @ui: column_format="timestamp_ms"
	TargetDate() TargetDate
	TaskKind() TaskKind
	Title() Title
	Description() Description
	BedID() BedID
	CropID() CropID
	VarietyID() VarietyID
	Priority() RowCount
	IsComplete() IsComplete
	ForecastSummary() Description
	Purpose() DemandPurpose
	WorkGroup() WorkGroup
	SkillLevel() SkillLevel
	EstHours() EstHours
	Headcount() Headcount
	WhyNote() WhyNote
	HowTo() HowTo
	MemberID() MemberID
	AssigneeName() Name
	CropName() Name
	VarietyName() Name
	BedName() Name
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

// FarmSite @xyz: storage="service", mesh="up", rows="FarmSiteRows"
type FarmSite interface {
	// FarmSiteID @ui: column_name="ID"
	FarmSiteID() FarmSiteID
	Origin() Origin
	FarmID() FarmID
	Latitude() Latitude
	Longitude() Longitude
	BedCount() Quantity
	BedMetres() BedMetres
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

// PlannedCrop @xyz: storage="service", mesh="up", rows="PlannedCropRows"
type PlannedCrop interface {
	// PlannedCropID @ui: column_name="ID"
	PlannedCropID() PlannedCropID
	Origin() Origin
	FarmID() FarmID
	BedID() BedID
	CropID() CropID
	VarietyID() VarietyID
	// PlantDate @ui: column_format="timestamp_ms"
	PlantDate() TargetDate
	PositionX() GardenPosition
	PositionY() GardenPosition
	SunAzimuth() Orientation
	CropName() Name
	VarietyName() Name
	Covered() SeasonExtension
	HasBedConflict() HasBedConflict
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

// HarvestWeek @xyz: storage="service", mesh="up", rows="HarvestWeekRows"
type HarvestWeek interface {
	// HarvestWeekID @ui: column_name="ID"
	HarvestWeekID() HarvestWeekID
	// Origin is the facility that computed the row (facility()); the center tells farms apart by it.
	Origin() Origin
	FarmID() FarmID
	CropID() CropID
	VarietyID() VarietyID
	ISOYear() ISOYear
	ISOWeek() ISOWeek
	Weight() Weight
	BedMetres() BedMetres
	KgPerBedMetre() KgPerBedMetre
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Crop(target Crop) Crop
	Variety(target Variety) Variety
}

// HarvestFarmVariety @xyz: storage="service", mesh="up", rows="HarvestFarmVarietyRows"
type HarvestFarmVariety interface {
	// HarvestFarmVarietyID @ui: column_name="ID"
	HarvestFarmVarietyID() HarvestFarmVarietyID
	// Origin is the facility that computed the row (facility()); the center tells farms apart by it.
	Origin() Origin
	FarmID() FarmID
	CropID() CropID
	VarietyID() VarietyID
	Weight() Weight
	BedMetres() BedMetres
	KgPerBedMetre() KgPerBedMetre
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Crop(target Crop) Crop
	Variety(target Variety) Variety
}

// SeedingWeek @xyz: storage="service", mesh="up", rows="SeedingWeekRows"
type SeedingWeek interface {
	// SeedingWeekID @ui: column_name="ID"
	SeedingWeekID() SeedingWeekID
	// Origin is the facility that computed the row (facility()); the center tells farms apart by it.
	Origin() Origin
	FarmID() FarmID
	CropID() CropID
	VarietyID() VarietyID
	ISOYear() ISOYear
	ISOWeek() ISOWeek
	SeedingCount() Quantity
	TraysTarget() TraysTarget
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Crop(target Crop) Crop
	Variety(target Variety) Variety
}

// DonationMonth @xyz: storage="service", mesh="up", rows="DonationMonthRows"
type DonationMonth interface {
	// DonationMonthID @ui: column_name="ID"
	DonationMonthID() DonationMonthID
	// Origin is the facility that computed the row (facility()); the center tells farms apart by it.
	Origin() Origin
	FarmID() FarmID
	Year() Year
	Month() Month
	Kg() Weight
	DonationCount() Quantity
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
}

// RegionalWindow @xyz: storage="service", mesh="shared", origin="center", rows="RegionalWindowRows"
type RegionalWindow interface {
	// RegionalWindowID @ui: column_name="ID"
	RegionalWindowID() RegionalWindowID
	CropID() CropID
	BestSowingWeek() BestSowingWeek
	FirstHarvestWeek() FirstHarvestWeek
	LastHarvestWeek() LastHarvestWeek
	FarmsReporting() Quantity
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Crop(target Crop) Crop
}

// VarietyBenchmark @xyz: storage="service", mesh="shared", origin="center", rows="VarietyBenchmarkRows"
type VarietyBenchmark interface {
	// VarietyBenchmarkID @ui: column_name="ID"
	VarietyBenchmarkID() VarietyBenchmarkID
	VarietyID() VarietyID
	MedianKgPerBedMetre() KgPerBedMetre
	FarmsReporting() Quantity
	// LastUpdate @ui: column_format="timestamp_ms"
	LastUpdate() LastUpdate
	Variety(target Variety) Variety
}
