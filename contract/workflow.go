package contract

// The workflow layer: the page graph of grow, declared the same way Spec declares the data graph.
//
// Like dvdrental, grow runs on the defaults alone: it has no client code (no service/public), every page
// below is one of a type's own list pages, served by the archetype's list handler and the generic list
// template (ui/shared/list), and every move is a plain move without an action. Each type's view, edit and
// create pages are reached through the type's own moves ({{ .Moves }}), which need no declaration here.
//
// What this graph mirrors:
//
//   - HomePage is the home page. Its moves with placement="sidebar" are the catalog: the sidebar lists
//     them on every page and the home page shows the same moves as its cards, in this order (Spec's order
//     and Spec's sidebar_icon).
//   - The breadcrumb's type crumb and its "+" are the current type's List and Create moves ({{ .Moves }});
//     its home / data / meta links leave the domain and are not pages of this graph.
//
// Annotations are documented in grace/dine/contract/workflow.go; no template writes a URL.

// Workflow is the root of the page graph, as Spec is the root of the data graph.
//
// The service rows are contract expressions: facilities publish only these aggregate records, stamped with
// Origin: facility(), and the center tells farms apart by Origin and FarmID to de-identify regional results.
// Workflow @xyz: value="HarvestWeekKey(farm int, variety int, year int, week int) = format('%d/%d/%d/%d', farm, variety, year, week)"
// Workflow @xyz: value="HarvestRowsForKey(key string) = filter(table(Harvest), HarvestWeekKey(.Transplant.Seeding.CropPlan.FarmID, .Transplant.Seeding.VarietyID, iso_year(.HarvestDate), iso_week(.HarvestDate)) == key and .Transplant.Bed.BedLength > 0)"
// Workflow @xyz: value="HarvestWeekKeys = sort_by(distinct(map(filter(table(Harvest), .Transplant.Bed.BedLength > 0), HarvestWeekKey(.Transplant.Seeding.CropPlan.FarmID, .Transplant.Seeding.VarietyID, iso_year(.HarvestDate), iso_week(.HarvestDate)))), #, false)"
// Workflow @xyz: value="HarvestFarmIDForWeek(key string) = first(HarvestRowsForKey(key)).Transplant.Seeding.CropPlan.FarmID"
// Workflow @xyz: value="HarvestCropIDForWeek(key string) = first(HarvestRowsForKey(key)).Transplant.Seeding.Variety.CropID"
// Workflow @xyz: value="HarvestVarietyIDForWeek(key string) = first(HarvestRowsForKey(key)).Transplant.Seeding.VarietyID"
// Workflow @xyz: value="HarvestISOYearForWeek(key string) = iso_year(first(HarvestRowsForKey(key)).HarvestDate)"
// Workflow @xyz: value="HarvestISOWeekForWeek(key string) = iso_week(first(HarvestRowsForKey(key)).HarvestDate)"
// Workflow @xyz: value="HarvestKgForWeek(key string) = sum(HarvestRowsForKey(key), .Weight)"
// Workflow @xyz: value="HarvestBedIDsForWeek(key string) = distinct(map(HarvestRowsForKey(key), .Transplant.BedID))"
// Workflow @xyz: value="HarvestBedLengthForWeek(key string, bed int) = max(map(filter(HarvestRowsForKey(key), .Transplant.BedID == bed), .Transplant.Bed.BedLength))"
// Workflow @xyz: value="HarvestBedMetresForWeek(key string) = sum(map(HarvestBedIDsForWeek(key), HarvestBedLengthForWeek(key, #)))"
// Workflow @xyz: value="HarvestWeekRows = map(HarvestWeekKeys, ({HarvestWeekID: #index + 1, Origin: facility(), FarmID: HarvestFarmIDForWeek(#), CropID: HarvestCropIDForWeek(#), VarietyID: HarvestVarietyIDForWeek(#), ISOYear: HarvestISOYearForWeek(#), ISOWeek: HarvestISOWeekForWeek(#), Weight: HarvestKgForWeek(#), BedMetres: HarvestBedMetresForWeek(#), KgPerBedMetre: HarvestKgForWeek(#) / HarvestBedMetresForWeek(#), LastUpdate: now()}))"
//
// Workflow @xyz: value="HarvestFarmVarietyKey(farm int, variety int) = format('%d/%d', farm, variety)"
// Workflow @xyz: value="HarvestFarmVarietyRowsForKey(key string) = filter(table(Harvest), HarvestFarmVarietyKey(.Transplant.Seeding.CropPlan.FarmID, .Transplant.Seeding.VarietyID) == key and .Transplant.Bed.BedLength > 0)"
// Workflow @xyz: value="HarvestFarmVarietyKeys = sort_by(distinct(map(filter(table(Harvest), .Transplant.Bed.BedLength > 0), HarvestFarmVarietyKey(.Transplant.Seeding.CropPlan.FarmID, .Transplant.Seeding.VarietyID))), #, false)"
// Workflow @xyz: value="HarvestBedIDsForFarmVariety(key string) = distinct(map(HarvestFarmVarietyRowsForKey(key), .Transplant.BedID))"
// Workflow @xyz: value="HarvestBedLengthForFarmVariety(key string, bed int) = max(map(filter(HarvestFarmVarietyRowsForKey(key), .Transplant.BedID == bed), .Transplant.Bed.BedLength))"
// Workflow @xyz: value="HarvestBedMetresForFarmVariety(key string) = sum(map(HarvestBedIDsForFarmVariety(key), HarvestBedLengthForFarmVariety(key, #)))"
// Workflow @xyz: value="HarvestKgForFarmVariety(key string) = sum(HarvestFarmVarietyRowsForKey(key), .Weight)"
// Workflow @xyz: value="HarvestFarmIDForVariety(key string) = first(HarvestFarmVarietyRowsForKey(key)).Transplant.Seeding.CropPlan.FarmID"
// Workflow @xyz: value="HarvestCropIDForVariety(key string) = first(HarvestFarmVarietyRowsForKey(key)).Transplant.Seeding.Variety.CropID"
// Workflow @xyz: value="HarvestVarietyIDForFarm(key string) = first(HarvestFarmVarietyRowsForKey(key)).Transplant.Seeding.VarietyID"
// Workflow @xyz: value="HarvestFarmVarietyRows = map(HarvestFarmVarietyKeys, ({HarvestFarmVarietyID: #index + 1, Origin: facility(), FarmID: HarvestFarmIDForVariety(#), CropID: HarvestCropIDForVariety(#), VarietyID: HarvestVarietyIDForFarm(#), Weight: HarvestKgForFarmVariety(#), BedMetres: HarvestBedMetresForFarmVariety(#), KgPerBedMetre: HarvestKgForFarmVariety(#) / HarvestBedMetresForFarmVariety(#), LastUpdate: now()}))"
//
// Workflow @xyz: value="SeedingWeekKey(farm int, variety int, year int, week int) = format('%d/%d/%d/%d', farm, variety, year, week)"
// Workflow @xyz: value="SeedingRowsForKey(key string) = filter(table(Seeding), SeedingWeekKey(.CropPlan.FarmID, .VarietyID, iso_year(.SeedingDate), iso_week(.SeedingDate)) == key)"
// Workflow @xyz: value="SeedingWeekKeys = sort_by(distinct(map(table(Seeding), SeedingWeekKey(.CropPlan.FarmID, .VarietyID, iso_year(.SeedingDate), iso_week(.SeedingDate)))), #, false)"
// Workflow @xyz: value="SeedingFarmIDForWeek(key string) = first(SeedingRowsForKey(key)).CropPlan.FarmID"
// Workflow @xyz: value="SeedingCropIDForWeek(key string) = first(SeedingRowsForKey(key)).Variety.CropID"
// Workflow @xyz: value="SeedingVarietyIDForWeek(key string) = first(SeedingRowsForKey(key)).VarietyID"
// Workflow @xyz: value="SeedingISOYearForWeek(key string) = iso_year(first(SeedingRowsForKey(key)).SeedingDate)"
// Workflow @xyz: value="SeedingISOWeekForWeek(key string) = iso_week(first(SeedingRowsForKey(key)).SeedingDate)"
// Workflow @xyz: value="SeedingWeekRows = map(SeedingWeekKeys, ({SeedingWeekID: #index + 1, Origin: facility(), FarmID: SeedingFarmIDForWeek(#), CropID: SeedingCropIDForWeek(#), VarietyID: SeedingVarietyIDForWeek(#), ISOYear: SeedingISOYearForWeek(#), ISOWeek: SeedingISOWeekForWeek(#), SeedingCount: len(SeedingRowsForKey(#)), TraysTarget: sum(SeedingRowsForKey(#), .TraysTarget), LastUpdate: now()}))"
//
// Workflow @xyz: value="DonationMonthKey(farm int, year int, month int) = format('%d/%d/%d', farm, year, month)"
// Workflow @xyz: value="DonationRowsForKey(key string) = filter(table(PantryDonation), DonationMonthKey(.Harvest.Transplant.Seeding.CropPlan.FarmID, year(.EventDate), month(.EventDate)) == key)"
// Workflow @xyz: value="DonationMonthKeys = sort_by(distinct(map(table(PantryDonation), DonationMonthKey(.Harvest.Transplant.Seeding.CropPlan.FarmID, year(.EventDate), month(.EventDate)))), #, false)"
// Workflow @xyz: value="DonationFarmIDForMonth(key string) = first(DonationRowsForKey(key)).Harvest.Transplant.Seeding.CropPlan.FarmID"
// Workflow @xyz: value="DonationYearForMonth(key string) = year(first(DonationRowsForKey(key)).EventDate)"
// Workflow @xyz: value="DonationMonthForMonth(key string) = month(first(DonationRowsForKey(key)).EventDate)"
// Workflow @xyz: value="DonationMonthRows = map(DonationMonthKeys, ({DonationMonthID: #index + 1, Origin: facility(), FarmID: DonationFarmIDForMonth(#), Year: DonationYearForMonth(#), Month: DonationMonthForMonth(#), Kg: sum(DonationRowsForKey(#), .Weight), DonationCount: len(DonationRowsForKey(#)), LastUpdate: now()}))"
//
// Workflow @xyz: value="RegionalFarmCount(crop int) = len(distinct(map(filter(table(SeedingWeek), .CropID == crop), format('%s/%d', .Origin, .FarmID))))"
// Workflow @xyz: value="RegionalHarvestCount(crop int) = len(filter(table(HarvestWeek), .CropID == crop))"
// Workflow @xyz: value="RegionalHarvestFarmCount(crop int) = len(distinct(map(filter(table(HarvestWeek), .CropID == crop), format('%s/%d', .Origin, .FarmID))))"
// Workflow @xyz: value="RegionalSowingFarmCount(crop int, week int) = len(distinct(map(filter(table(SeedingWeek), .CropID == crop and .ISOWeek == week), format('%s/%d', .Origin, .FarmID))))"
// Workflow @xyz: value="RegionalSowingWeeks(crop int) = sort_by(filter(distinct(map(filter(table(SeedingWeek), .CropID == crop), .ISOWeek)), RegionalSowingFarmCount(crop, #) >= 3), #, false)"
// Workflow @xyz: value="RegionalBestSowingWeek(crop int) = first(sort_by(RegionalSowingWeeks(crop), RegionalSowingFarmCount(crop, #), true))"
// Workflow @xyz: value="RegionalFirstHarvestWeek(crop int) = min(map(filter(table(HarvestWeek), .CropID == crop), .ISOWeek))"
// Workflow @xyz: value="RegionalLastHarvestWeek(crop int) = max(map(filter(table(HarvestWeek), .CropID == crop), .ISOWeek))"
// Workflow @xyz: value="RegionalCropIDs = sort_by(filter(distinct(map(table(SeedingWeek), .CropID)), RegionalFarmCount(#) >= 3 and RegionalHarvestFarmCount(#) >= 3 and len(RegionalSowingWeeks(#)) > 0), #, false)"
// Workflow @xyz: value="RegionalWindowRows = map(RegionalCropIDs, ({RegionalWindowID: #index + 1, CropID: #, BestSowingWeek: RegionalBestSowingWeek(#), FirstHarvestWeek: RegionalFirstHarvestWeek(#), LastHarvestWeek: RegionalLastHarvestWeek(#), FarmsReporting: RegionalHarvestFarmCount(#), LastUpdate: now()}))"
//
// Workflow @xyz: value="FarmVarietyKey(origin string, farm int, variety int) = format('%s/%d/%d', origin, farm, variety)"
// Workflow @xyz: value="FarmVarietyRowsForKey(key string) = filter(table(HarvestFarmVariety), FarmVarietyKey(.Origin, .FarmID, .VarietyID) == key)"
// Workflow @xyz: value="FarmVarietyKeys = sort_by(distinct(map(table(HarvestFarmVariety), FarmVarietyKey(.Origin, .FarmID, .VarietyID))), #, false)"
// Workflow @xyz: value="FarmVarietyIDForKey(key string) = first(FarmVarietyRowsForKey(key)).VarietyID"
// Workflow @xyz: value="FarmVarietyYieldForKey(key string) = first(FarmVarietyRowsForKey(key)).KgPerBedMetre"
// Workflow @xyz: value="FarmVarietyKeysForID(variety int) = filter(FarmVarietyKeys, FarmVarietyIDForKey(#) == variety)"
// Workflow @xyz: value="VarietyFarmCount(variety int) = len(FarmVarietyKeysForID(variety))"
// Workflow @xyz: value="VarietyIDsForBenchmark = sort_by(filter(distinct(map(table(HarvestFarmVariety), .VarietyID)), VarietyFarmCount(#) >= 3), #, false)"
// Workflow @xyz: value="VarietyMedianYield(variety int) = quantile(map(FarmVarietyKeysForID(variety), FarmVarietyYieldForKey(#)), 0.5)"
// Workflow @xyz: value="VarietyBenchmarkRows = map(VarietyIDsForBenchmark, ({VarietyBenchmarkID: #index + 1, VarietyID: #, MedianKgPerBedMetre: VarietyMedianYield(#), FarmsReporting: VarietyFarmCount(#), LastUpdate: now()}))"
// Workflow @xyz: value="DemandFarmID(id int) = first(filter(table(Demand), .DemandID == id)).FarmID"
// Workflow @xyz: value="DemandVarietyID(id int) = first(filter(table(Demand), .DemandID == id)).VarietyID"
// Workflow @xyz: value="DemandYear(id int) = first(filter(table(Demand), .DemandID == id)).Year"
// Workflow @xyz: value="DemandStartWeek(id int) = first(filter(table(Demand), .DemandID == id)).StartWeek"
// Workflow @xyz: value="DemandEndWeek(id int) = first(filter(table(Demand), .DemandID == id)).EndWeek"
// Workflow @xyz: value="DemandWeeklyKg(id int) = first(filter(table(Demand), .DemandID == id)).WeeklyKg"
// Workflow @xyz: value="DemandPricePerKg(id int) = first(filter(table(Demand), .DemandID == id)).PricePerKg"
// Workflow @xyz: value="DemandWindowWeeks(id int) = DemandEndWeek(id) >= DemandStartWeek(id) ? DemandEndWeek(id) - DemandStartWeek(id) + 1 : (52 - DemandStartWeek(id) + 1) + DemandEndWeek(id)"
// Workflow @xyz: value="DemandStartDate(id int) = iso_week_start(DemandYear(id), DemandStartWeek(id))"
// Workflow @xyz: value="DemandEndDate(id int) = add_days(iso_week_start(DemandYear(id) + (DemandEndWeek(id) < DemandStartWeek(id) ? 1 : 0), DemandEndWeek(id)), 6)"
// Workflow @xyz: value="DemandTotalDesiredKg(id int) = DemandWeeklyKg(id) * DemandWindowWeeks(id)"
// Workflow @xyz: value="DemandHarvestWindow(id int) = max(1, first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).HarvestWindow)"
// Workflow @xyz: value="DemandYield(id int) = max(0.05, first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).YieldKgPerBedMetre)"
// Workflow @xyz: value="DemandPlanMargin(id int) = max(1.0, first(filter(table(Farm), .FarmID == DemandFarmID(id))).PlanMargin)"
// Workflow @xyz: value="DemandBedCount(id int) = count(filter(table(Bed), .FarmID == DemandFarmID(id)), true)"
// Workflow @xyz: value="DemandStepDays(id int) = max(7, min(14, DemandHarvestWindow(id)))"
// Workflow @xyz: value="DemandSuccessionCount(id int) = len(range(0, DemandWindowWeeks(id) * 7, DemandStepDays(id)))"
// Workflow @xyz: value="DemandFarmSequenceOffset(id int) = sum(map(filter(table(Demand), .FarmID == DemandFarmID(id) and .DemandID < id), DemandSuccessionCount(.DemandID)))"
// Workflow @xyz: value="DemandBedID(id int, slot int) = sort_by(filter(table(Bed), .FarmID == DemandFarmID(id)), .BedID, false)[(DemandFarmSequenceOffset(id) + slot) % DemandBedCount(id)].BedID"
// Workflow @xyz: value="DemandBedLength(id int, slot int) = first(filter(table(Bed), .BedID == DemandBedID(id, slot))).BedLength"
// Workflow @xyz: value="DemandBedName(id int, slot int) = first(filter(table(Bed), .BedID == DemandBedID(id, slot))).Name"
// Workflow @xyz: value="DemandBedPositionX(id int, slot int) = first(filter(table(Bed), .BedID == DemandBedID(id, slot))).PositionX"
// Workflow @xyz: value="DemandBedPositionY(id int, slot int) = first(filter(table(Bed), .BedID == DemandBedID(id, slot))).PositionY"
// Workflow @xyz: value="DemandCropName(id int) = first(filter(table(Crop), .CropID == first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).CropID)).Name"
// Workflow @xyz: value="DemandVarietyName(id int) = first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).Name"
// Workflow @xyz: value="DemandCropFamilyID(id int) = first(filter(table(Crop), .CropID == first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).CropID)).CropFamilyID"
// Workflow @xyz: value="DemandSowMethod(id int) = first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).SowMethod"
// Workflow @xyz: value="DemandBedMetres(id int) = DemandWeeklyKg(id) * DemandHarvestWindow(id) / 7.0 / DemandYield(id) * DemandPlanMargin(id)"
// Workflow @xyz: value="DemandPlantCount(id int) = ceil(DemandBedMetres(id) * 100.0 * max(1, first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).RowsPerBed) / max(1, first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).InRowSpacing))"
// Workflow @xyz: value="DemandTrayCount(id int) = DemandSowMethod(id) == 'direct' ? 0 : ceil(DemandPlantCount(id) / float(max(1, first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).TraySize)))"
// Workflow @xyz: value="DemandSeedsNeeded(id int) = ceil(DemandPlantCount(id) * max(1, first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).SeedsPerCell))"
// Workflow @xyz: value="DemandAvailableSeeds(id int) = sum(filter(table(SeedInventory), .VarietyID == DemandVarietyID(id)), .Quantity)"
// Workflow @xyz: value="DemandSeedShortfall(id int) = max(0, DemandSeedsNeeded(id) - DemandAvailableSeeds(id))"
// Workflow @xyz: value="DemandLatitude(farm int) = first(filter(table(Farm), .FarmID == farm)).Latitude"
// Workflow @xyz: value="DemandLongitude(farm int) = first(filter(table(Farm), .FarmID == farm)).Longitude"
// Workflow @xyz: value="DateDayText(value int) = value < 10 ? format('0%d', value) : format('%d', value)"
// Workflow @xyz: value="DayStart(dt time) = date(format('%d-%s-%sT00:00:00Z', year(dt), DateDayText(month(dt)), DateDayText(day(dt))))"
// Workflow @xyz: value="PersephoneStartOffset(lat float, dt time) = let offsets = filter(range(1, 367, 1), day_length(lat, add_days(dt, -#)) < 10.0 and day_length(lat, add_days(dt, -# - 1)) >= 10.0); len(offsets) > 0 ? min(offsets) : 0"
// Workflow @xyz: value="PersephoneStart(lat float, dt time) = add_days(dt, -PersephoneStartOffset(lat, dt))"
// Workflow @xyz: value="DemandPersephoneStart(id int, dt time) = PersephoneStart(DemandLatitude(DemandFarmID(id)), dt)"
// Workflow @xyz: value="DemandTransplantDate(id int, offset int) = let v = first(filter(table(Variety), .VarietyID == DemandVarietyID(id))); let harvest = add_days(DemandStartDate(id), offset); let lat = DemandLatitude(DemandFarmID(id)); let normal = add_days(harvest, -v.DaysToMaturity); day_length(lat, harvest) < 10.0 and PersephoneStartOffset(lat, harvest) > 0 ? min(normal, add_days(DemandPersephoneStart(id, harvest), -v.DaysToMaturity)) : normal"
// Workflow @xyz: value="DemandSowDate(id int, offset int) = DemandSowMethod(id) == 'direct' ? DemandTransplantDate(id, offset) : add_days(DemandTransplantDate(id, offset), -first(filter(table(Variety), .VarietyID == DemandVarietyID(id))).DaysInTray)"
// Workflow @xyz: value="DemandFirstHarvestDate(id int, offset int) = add_days(DemandStartDate(id), offset)"
// Workflow @xyz: value="DemandLastHarvestDate(id int, offset int) = let candidate = add_days(DemandFirstHarvestDate(id, offset), DemandHarvestWindow(id) - 1); candidate <= DemandEndDate(id) ? candidate : DemandEndDate(id)"
// Workflow @xyz: value="DemandLastFrostDate(id int) = first(filter(table(Farm), .FarmID == DemandFarmID(id))).LastFrostDate"
// Workflow @xyz: value="DemandLastFrostForDate(id int, dt time) = let frost = DemandLastFrostDate(id); date(format('%d-%s-%sT12:00:00Z', year(dt), DateDayText(month(frost)), DateDayText(day(frost))))"
// Workflow @xyz: value="DemandFirstFrostForDate(id int, dt time) = let frost = first(filter(table(Farm), .FarmID == DemandFarmID(id))).FirstFrostDate; date(format('%d-%s-%sT12:00:00Z', year(dt), DateDayText(month(frost)), DateDayText(day(frost))))"
// Workflow @xyz: value="DemandUncoverDate(id int, offset int) = let transplant = DemandTransplantDate(id, offset); let frost = DemandLastFrostForDate(id, transplant); let yearOffset = transplant >= frost ? 1 : 0; add_days(date(format('%d-%s-%sT12:00:00Z', year(transplant) + yearOffset, DateDayText(month(frost)), DateDayText(day(frost)))), 1)"
// Workflow @xyz: value="DemandExpectedWeeklyKg(id int, slot int) = min(DemandWeeklyKg(id), min(DemandBedMetres(id), float(DemandBedLength(id, slot))) * DemandYield(id) * 7 / DemandHarvestWindow(id))"
// Workflow @xyz: value="DemandCovered(id int, offset int) = let v = first(filter(table(Variety), .VarietyID == DemandVarietyID(id))); let harvest = DemandFirstHarvestDate(id, offset); (!v.FrostHardy and (DemandTransplantDate(id, offset) < DemandLastFrostForDate(id, DemandTransplantDate(id, offset)) or harvest > DemandFirstFrostForDate(id, harvest))) or (day_length(DemandLatitude(DemandFarmID(id)), harvest) < 10.0 and not v.WinterHardy)"
// Workflow @xyz: value="DemandRemoveCover(id int, offset int) = let harvest = DemandFirstHarvestDate(id, offset); DemandCovered(id, offset) and (DemandTransplantDate(id, offset) < DemandLastFrostForDate(id, DemandTransplantDate(id, offset)) or harvest > DemandFirstFrostForDate(id, harvest))"
// Workflow @xyz: value="FarmBedCount(id int) = count(filter(table(Bed), .FarmID == id), true)"
// Workflow @xyz: value="FarmBedMetres(id int) = sum(map(filter(table(Bed), .FarmID == id), float(.BedLength)))"
// Workflow @xyz: value="FarmLatitude(id int) = first(filter(table(Farm), .FarmID == id)).Latitude"
// Workflow @xyz: value="FarmLongitude(id int) = first(filter(table(Farm), .FarmID == id)).Longitude"
// Workflow @xyz: value="DemandRowsForID(id int) = map(range(0, DemandWindowWeeks(id) * 7, DemandStepDays(id)), (let bed = DemandBedID(id, #index); let harvest = DemandFirstHarvestDate(id, #); let lastHarvest = DemandLastHarvestDate(id, #); let farm = first(filter(table(Farm), .FarmID == DemandFarmID(id))); let v = first(filter(table(Variety), .VarietyID == DemandVarietyID(id))); ({SuccessionID: id * 1000 + #index + 1, DemandID: id, FarmID: DemandFarmID(id), BedID: bed, CropID: v.CropID, VarietyID: DemandVarietyID(id), CropName: DemandCropName(id), VarietyName: DemandVarietyName(id), BedName: DemandBedName(id, #index), SuccessionNumber: #index + 1, SowDate: DemandSowDate(id, #), TransplantDate: DemandTransplantDate(id, #), FirstHarvestDate: harvest, LastHarvestDate: lastHarvest, BedClearDate: add_days(lastHarvest, 1 + max(0, farm.ResetBufferDays)), BedMetres: DemandBedMetres(id), PlantCount: DemandPlantCount(id), TrayCount: DemandTrayCount(id), SeedsNeeded: DemandSeedsNeeded(id), ExpectedWeeklyKg: DemandExpectedWeeklyKg(id, #index), ExpectedRevenue: DemandExpectedWeeklyKg(id, #index) * DemandPricePerKg(id), CropFamilyID: DemandCropFamilyID(id), SowMethod: DemandSowMethod(id), Purpose: first(filter(table(Demand), .DemandID == id)).Purpose, RowsPerBed: v.RowsPerBed, InRowSpacing: v.InRowSpacing, Covered: DemandCovered(id, #), PersephoneWindow: day_length(DemandLatitude(DemandFarmID(id)), harvest) < 10.0, PersephoneHold: v.WinterHardy and day_length(DemandLatitude(DemandFarmID(id)), harvest) < 10.0 and PersephoneStartOffset(DemandLatitude(DemandFarmID(id)), harvest) > 0 and DemandTransplantDate(id, #) < DemandPersephoneStart(id, harvest), RemoveCover: DemandRemoveCover(id, #), RemoveCoverDate: DemandUncoverDate(id, #), HasBedConflict: DemandBedMetres(id) > float(DemandBedLength(id, #index)), LastUpdate: now()})))"
// Workflow @xyz: value="SuccessionBase = flatten(map(filter(table(Demand), DemandBedCount(.DemandID) > 0 and DemandHarvestWindow(.DemandID) > 0), DemandRowsForID(.DemandID)))"
// Workflow @xyz: value="DemandOverlapCount(id int) = let s = first(filter(SuccessionBase, .SuccessionID == id)); count(filter(SuccessionBase, .SuccessionID != id and .BedID == s.BedID and .TransplantDate <= s.BedClearDate and s.TransplantDate <= .BedClearDate), true)"
// Workflow @xyz: value="DemandOverlapBedMetres(id int) = let s = first(filter(SuccessionBase, .SuccessionID == id)); sum(map(filter(SuccessionBase, .SuccessionID != id and .FarmID == s.FarmID and .TransplantDate <= s.BedClearDate and s.TransplantDate <= .BedClearDate), .BedMetres))"
// Workflow @xyz: value="DemandBedAvailable(id int) = let s = first(filter(SuccessionBase, .SuccessionID == id)); max(0.0, FarmBedMetres(s.FarmID) - DemandOverlapBedMetres(id))"
// Workflow @xyz: value="DemandBedShortfall(id int) = let s = first(filter(SuccessionBase, .SuccessionID == id)); max(0.0, s.BedMetres - min(DemandBedAvailable(id), float(DemandBedLength(s.DemandID, s.SuccessionNumber - 1))))"
// Workflow @xyz: value="DemandRotationConflict(id int) = let s = first(filter(SuccessionBase, .SuccessionID == id)); let minYears = max(1, first(filter(table(CropFamily), .CropFamilyID == s.CropFamilyID)).MinRotationYears); count(filter(table(BedRotation), .BedID == s.BedID and .CropFamilyID == s.CropFamilyID and .Year < year(s.TransplantDate) and .Year >= year(s.TransplantDate) - minYears), true) > 0"
// Workflow @xyz: value="DemandNurseryShortfall(id int) = let s = first(filter(SuccessionBase, .SuccessionID == id)); let farm = first(filter(table(Farm), .FarmID == s.FarmID)); let occupied = sum(map(filter(SuccessionBase, .FarmID == s.FarmID and .SuccessionID != s.SuccessionID and .SowMethod != 'direct' and .SowDate <= s.TransplantDate and s.SowDate <= .TransplantDate), .TrayCount)); max(0, s.TrayCount - max(0, farm.NurseryTrays - occupied))"
// Workflow @xyz: value="DemandCompostNeed(id int) = first(filter(SuccessionBase, .SuccessionID == id)).BedMetres * 5.0"
// Workflow @xyz: value="DemandCompostShortfall(id int) = let s = first(filter(SuccessionBase, .SuccessionID == id)); max(0.0, DemandCompostNeed(id) - first(filter(table(Farm), .FarmID == s.FarmID)).CompostKg)"
// Workflow @xyz: value="DemandRowCoverNeed(id int) = let s = first(filter(SuccessionBase, .SuccessionID == id)); s.Covered ? s.BedMetres : 0.0"
// Workflow @xyz: value="DemandRowCoverShortfall(id int) = let s = first(filter(SuccessionBase, .SuccessionID == id)); max(0.0, DemandRowCoverNeed(id) - first(filter(table(Farm), .FarmID == s.FarmID)).RowCoverMetres)"
// Workflow @xyz: value="SuccessionRows = map(SuccessionBase, (let s = #; let dateOverlap = DemandOverlapCount(s.SuccessionID) > 0; let rotationConflict = DemandRotationConflict(s.SuccessionID); let bedShortfall = DemandBedShortfall(s.SuccessionID); ({SuccessionID: s.SuccessionID, DemandID: s.DemandID, FarmID: s.FarmID, BedID: s.BedID, CropID: s.CropID, VarietyID: s.VarietyID, SuccessionNumber: s.SuccessionNumber, SowDate: s.SowDate, TransplantDate: s.TransplantDate, FirstHarvestDate: s.FirstHarvestDate, LastHarvestDate: s.LastHarvestDate, BedClearDate: s.BedClearDate, BedMetres: s.BedMetres, PlantCount: s.PlantCount, TrayCount: s.TrayCount, ExpectedWeeklyKg: s.ExpectedWeeklyKg, ExpectedRevenue: s.ExpectedRevenue, CropName: s.CropName, VarietyName: s.VarietyName, BedName: s.BedName, CropFamilyID: s.CropFamilyID, SowMethod: s.SowMethod, Purpose: s.Purpose, RowsPerBed: s.RowsPerBed, InRowSpacing: s.InRowSpacing, SeedsNeeded: s.SeedsNeeded, SeedShortfall: DemandSeedShortfall(s.DemandID), NurseryShortfall: DemandNurseryShortfall(s.SuccessionID), CompostShortfall: DemandCompostShortfall(s.SuccessionID), RowCoverShortfall: DemandRowCoverShortfall(s.SuccessionID), BedShortfall: bedShortfall, DateOverlap: dateOverlap, RotationConflict: rotationConflict, PersephoneHold: s.PersephoneHold, ConflictReason: dateOverlap ? 'date_overlap' : rotationConflict ? 'rotation' : bedShortfall > 0.0 ? 'space' : '', RequiredCompostKg: DemandCompostNeed(s.SuccessionID), RequiredRowCoverMetres: DemandRowCoverNeed(s.SuccessionID), Covered: s.Covered, PersephoneWindow: s.PersephoneWindow, RemoveCover: s.RemoveCover, RemoveCoverDate: s.RemoveCoverDate, HasBedConflict: bedShortfall > 0.0 or dateOverlap or rotationConflict or s.HasBedConflict, LastUpdate: now()})))"
// Workflow @xyz: value="DoneTaskKeys = map(filter(table(Chore), .IsComplete), .TaskKey)"
// Workflow @xyz: value="WorkMembers(farm int, skill string) = sort_by(filter(table(Member), .Active and .FarmID == farm and (skill == 'any' or .SkillLevel == 'experienced' or (skill == 'guided' and .SkillLevel == 'guided'))), .MemberID, false)"
// Workflow @xyz: value="WorkAssigneeID(task int, farm int, skill string) = let members = WorkMembers(farm, skill); len(members) > 0 ? members[task % len(members)].MemberID : 0"
// Workflow @xyz: value="WorkAssigneeName(task int, farm int, skill string) = let members = WorkMembers(farm, skill); len(members) > 0 ? format('%s %s', members[task % len(members)].FirstName, members[task % len(members)].LastName) : 'Unassigned'"
// Workflow @xyz: value="WorkHours(kind string, plants float, bed float) = kind == 'plant' ? 0.5 + plants / 250.0 : kind == 'harvest' ? max(0.5, bed * 0.4) : kind == 'clean' ? max(0.5, bed * 0.25) : kind == 'seed' ? max(0.25, plants / 500.0) : max(0.5, bed * 0.2)"
// Workflow @xyz: value="WorkHeadcount(hours float) = max(1, ceil(hours / 2.0))"
// Workflow @xyz: value="TaskSowRows = map(SuccessionRows, ({TaskID: .SuccessionID * 10 + 1, TaskKey: format('%d/%d/seed', .FarmID, .SuccessionID), FarmID: .FarmID, MemberID: WorkAssigneeID(.SuccessionID * 10 + 1, .FarmID, 'guided'), AssigneeName: WorkAssigneeName(.SuccessionID * 10 + 1, .FarmID, 'guided'), TargetDate: .SowDate, TaskKind: 'seed', WorkGroup: 'seed', Title: .SowMethod == 'direct' ? 'Sow a bed row' : 'Start seedlings', Description: .SowMethod == 'direct' ? 'Sow the planned rows directly into the prepared bed.' : 'Fill and label the planned tray or soil blocks, then sow.', WhyNote: 'Starting on this date gives the crop time to reach the planned harvest window.', HowTo: format('%s: %d rows, %d cm between plants; prepare %.0f plants in %.0f trays.', .VarietyName, .RowsPerBed, .InRowSpacing, .PlantCount, .TrayCount), EstHours: WorkHours('seed', .PlantCount, .BedMetres), Headcount: WorkHeadcount(WorkHours('seed', .PlantCount, .BedMetres)), SkillLevel: 'guided', Purpose: .Purpose, BedID: .BedID, CropID: .CropID, VarietyID: .VarietyID, CropName: .CropName, VarietyName: .VarietyName, BedName: .BedName, Priority: 2, IsComplete: format('%d/%d/seed', .FarmID, .SuccessionID) in DoneTaskKeys, ForecastSummary: '', LastUpdate: now()}))"
// Workflow @xyz: value="TaskBedPrepRows = map(SuccessionRows, ({TaskID: .SuccessionID * 10 + 2, TaskKey: format('%d/%d/bed', .FarmID, .SuccessionID), FarmID: .FarmID, MemberID: WorkAssigneeID(.SuccessionID * 10 + 2, .FarmID, 'any'), AssigneeName: WorkAssigneeName(.SuccessionID * 10 + 2, .FarmID, 'any'), TargetDate: add_days(.TransplantDate, -7), TaskKind: 'bed', WorkGroup: 'bed', Title: 'Prepare the planting bed', Description: 'Remove old plant material, loosen the surface, and add the planned compost.', WhyNote: 'A clean, ready bed avoids delaying the planting date.', HowTo: format('Mark out %.1f metres, spread %.1f kg of compost, and keep paths clear.', .BedMetres, .RequiredCompostKg), EstHours: WorkHours('bed', .PlantCount, .BedMetres), Headcount: WorkHeadcount(WorkHours('bed', .PlantCount, .BedMetres)), SkillLevel: 'any', Purpose: .Purpose, BedID: .BedID, CropID: .CropID, VarietyID: .VarietyID, CropName: .CropName, VarietyName: .VarietyName, BedName: .BedName, Priority: 2, IsComplete: format('%d/%d/bed', .FarmID, .SuccessionID) in DoneTaskKeys, ForecastSummary: '', LastUpdate: now()}))"
// Workflow @xyz: value="TaskTransplantRows = map(SuccessionRows, ({TaskID: .SuccessionID * 10 + 3, TaskKey: format('%d/%d/plant', .FarmID, .SuccessionID), FarmID: .FarmID, MemberID: WorkAssigneeID(.SuccessionID * 10 + 3, .FarmID, 'guided'), AssigneeName: WorkAssigneeName(.SuccessionID * 10 + 3, .FarmID, 'guided'), TargetDate: .TransplantDate, TaskKind: 'plant', WorkGroup: 'plant', Title: 'Plant the succession', Description: 'Plant at the marked spacing and water in gently.', WhyNote: 'Correct spacing leaves room for healthy growth and an even harvest.', HowTo: format('Plant %d rows, %d cm apart within the row, across %.1f metres; water the bed.', .RowsPerBed, .InRowSpacing, .BedMetres), EstHours: WorkHours('plant', .PlantCount, .BedMetres), Headcount: WorkHeadcount(WorkHours('plant', .PlantCount, .BedMetres)), SkillLevel: 'guided', Purpose: .Purpose, BedID: .BedID, CropID: .CropID, VarietyID: .VarietyID, CropName: .CropName, VarietyName: .VarietyName, BedName: .BedName, Priority: 1, IsComplete: format('%d/%d/plant', .FarmID, .SuccessionID) in DoneTaskKeys, ForecastSummary: '', LastUpdate: now()}))"
// Workflow @xyz: value="TaskCoverRows = map(filter(SuccessionRows, .Covered), ({TaskID: .SuccessionID * 10 + 4, TaskKey: format('%d/%d/cover', .FarmID, .SuccessionID), FarmID: .FarmID, MemberID: WorkAssigneeID(.SuccessionID * 10 + 4, .FarmID, 'guided'), AssigneeName: WorkAssigneeName(.SuccessionID * 10 + 4, .FarmID, 'guided'), TargetDate: add_days(.TransplantDate, -1), TaskKind: 'cover', WorkGroup: 'care', Title: 'Protect this bed', Description: 'Secure a row cover or check that the growing structure closes safely.', WhyNote: 'Cover reduces frost exposure; check vents and edges so it does not overheat or lift.', HowTo: format('Cover %.1f metres, secure all edges, and leave a safe way to vent on sunny days.', .RequiredRowCoverMetres), EstHours: WorkHours('cover', .PlantCount, .BedMetres), Headcount: WorkHeadcount(WorkHours('cover', .PlantCount, .BedMetres)), SkillLevel: 'guided', Purpose: .Purpose, BedID: .BedID, CropID: .CropID, VarietyID: .VarietyID, CropName: .CropName, VarietyName: .VarietyName, BedName: .BedName, Priority: 1, IsComplete: format('%d/%d/cover', .FarmID, .SuccessionID) in DoneTaskKeys, ForecastSummary: '', LastUpdate: now()}))"
// Workflow @xyz: value="TaskUncoverRows = map(filter(SuccessionRows, .RemoveCover), ({TaskID: .SuccessionID * 10 + 6, TaskKey: format('%d/%d/uncover', .FarmID, .SuccessionID), FarmID: .FarmID, MemberID: WorkAssigneeID(.SuccessionID * 10 + 6, .FarmID, 'guided'), AssigneeName: WorkAssigneeName(.SuccessionID * 10 + 6, .FarmID, 'guided'), TargetDate: .RemoveCoverDate, TaskKind: 'uncover', WorkGroup: 'care', Title: 'Check whether cover can come off', Description: 'Confirm the frost window has passed, then remove or open the cover.', WhyNote: 'Uncovering at the right time prevents overheating and keeps plants growing.', HowTo: 'Check the local forecast first, remove the cover carefully, and store it dry.', EstHours: WorkHours('uncover', .PlantCount, .BedMetres), Headcount: 1.0, SkillLevel: 'guided', Purpose: .Purpose, BedID: .BedID, CropID: .CropID, VarietyID: .VarietyID, CropName: .CropName, VarietyName: .VarietyName, BedName: .BedName, Priority: 2, IsComplete: format('%d/%d/uncover', .FarmID, .SuccessionID) in DoneTaskKeys, ForecastSummary: '', LastUpdate: now()}))"
// Workflow @xyz: value="TaskWeedRows = flatten(map(SuccessionRows, (let s = #; map(range(2), ({TaskID: s.SuccessionID * 10 + 7 + #index, TaskKey: format('%d/%d/weed/%d', s.FarmID, s.SuccessionID, #index + 1), FarmID: s.FarmID, MemberID: WorkAssigneeID(s.SuccessionID * 10 + 7 + #index, s.FarmID, 'any'), AssigneeName: WorkAssigneeName(s.SuccessionID * 10 + 7 + #index, s.FarmID, 'any'), TargetDate: add_days(s.TransplantDate, 14 + #index * 21), TaskKind: 'weed', WorkGroup: 'care', Title: 'Check and weed the bed', Description: 'Remove weeds while they are small and check soil moisture.', WhyNote: 'Small, regular visits reduce competition and keep watering effective.', HowTo: 'Pull weeds gently by the roots, avoid disturbing crop roots, and leave the bed tidy.', EstHours: WorkHours('weed', s.PlantCount, s.BedMetres), Headcount: WorkHeadcount(WorkHours('weed', s.PlantCount, s.BedMetres)), SkillLevel: 'any', Purpose: s.Purpose, BedID: s.BedID, CropID: s.CropID, VarietyID: s.VarietyID, CropName: s.CropName, VarietyName: s.VarietyName, BedName: s.BedName, Priority: 2, IsComplete: format('%d/%d/weed/%d', s.FarmID, s.SuccessionID, #index + 1) in DoneTaskKeys, ForecastSummary: '', LastUpdate: now()})))))"
// Workflow @xyz: value="TaskHarvestRows = flatten(map(SuccessionRows, (let s = #; map(range(0, days_between(s.FirstHarvestDate, s.LastHarvestDate) + 1, 7), ({TaskID: s.SuccessionID * 100 + 10 + #index, TaskKey: format('%d/%d/harvest/%d', s.FarmID, s.SuccessionID, #index + 1), FarmID: s.FarmID, MemberID: WorkAssigneeID(s.SuccessionID * 100 + 10 + #index, s.FarmID, 'any'), AssigneeName: WorkAssigneeName(s.SuccessionID * 100 + 10 + #index, s.FarmID, 'any'), TargetDate: add_days(s.FirstHarvestDate, #), TaskKind: 'harvest', WorkGroup: 'harvest', Title: 'Harvest and share the crop', Description: 'Harvest only what is ready and record the amount gathered.', WhyNote: 'Frequent picking keeps quality high and helps the group plan meals and donations.', HowTo: 'Use clean containers, check for ripe produce, weigh the harvest, and route it to the household or community share.', EstHours: WorkHours('harvest', s.PlantCount, s.BedMetres), Headcount: WorkHeadcount(WorkHours('harvest', s.PlantCount, s.BedMetres)), SkillLevel: 'any', Purpose: s.Purpose, BedID: s.BedID, CropID: s.CropID, VarietyID: s.VarietyID, CropName: s.CropName, VarietyName: s.VarietyName, BedName: s.BedName, Priority: 1, IsComplete: format('%d/%d/harvest/%d', s.FarmID, s.SuccessionID, #index + 1) in DoneTaskKeys, ForecastSummary: '', LastUpdate: now()})))))"
// Workflow @xyz: value="TaskCleanRows = map(SuccessionRows, ({TaskID: .SuccessionID * 10 + 5, TaskKey: format('%d/%d/clean', .FarmID, .SuccessionID), FarmID: .FarmID, MemberID: WorkAssigneeID(.SuccessionID * 10 + 5, .FarmID, 'any'), AssigneeName: WorkAssigneeName(.SuccessionID * 10 + 5, .FarmID, 'any'), TargetDate: .BedClearDate, TaskKind: 'clean', WorkGroup: 'clean', Title: 'Reset the bed', Description: 'Remove spent plants, record the result, and prepare the next rotation.', WhyNote: 'Clearing the bed on time makes space for the next planting and reduces disease carry-over.', HowTo: 'Pull crop debris, sort usable material for compost, clean tools, and update the bed record.', EstHours: WorkHours('clean', .PlantCount, .BedMetres), Headcount: WorkHeadcount(WorkHours('clean', .PlantCount, .BedMetres)), SkillLevel: 'any', Purpose: .Purpose, BedID: .BedID, CropID: .CropID, VarietyID: .VarietyID, CropName: .CropName, VarietyName: .VarietyName, BedName: .BedName, Priority: 3, IsComplete: format('%d/%d/clean', .FarmID, .SuccessionID) in DoneTaskKeys, ForecastSummary: '', LastUpdate: now()}))"
// Workflow @xyz: value="TaskForecastRows = map(filter(table(Forecast), .ForecastDate >= add_days(now(), -7) and .ForecastDate <= add_days(now(), 7) and (.RainMillimetres < 2 or .MinimumCelsius <= 0 or .MaximumCelsius >= 28)), ({TaskID: 900000 + .ForecastID, TaskKey: format('%d/forecast/%d', .FarmID, .ForecastID), FarmID: .FarmID, MemberID: WorkAssigneeID(900000 + .ForecastID, .FarmID, 'any'), AssigneeName: WorkAssigneeName(900000 + .ForecastID, .FarmID, 'any'), TargetDate: .ForecastDate, TaskKind: .MinimumCelsius <= 0 ? 'cover' : .MaximumCelsius >= 28 ? 'vent' : 'water', WorkGroup: 'care', Title: .MinimumCelsius <= 0 ? 'Protect crops from frost' : .MaximumCelsius >= 28 ? 'Vent growing structures' : 'Water and check soil', Description: .Summary, WhyNote: .MinimumCelsius <= 0 ? 'A hard freeze can damage exposed crops.' : .MaximumCelsius >= 28 ? 'A covered bed can overheat even when the air feels mild.' : 'Dry weather can stress young plants and covered beds.', HowTo: .MinimumCelsius <= 0 ? 'Check frost-sensitive beds, secure covers, and follow the local forecast.' : .MaximumCelsius >= 28 ? 'Open vents or lift row cover during the warmest part of the day, then close it before cold returns.' : 'Check soil below the surface and water the root zone if it is dry.', EstHours: .MinimumCelsius <= 0 ? 1.0 : .MaximumCelsius >= 28 ? 1.5 : 1.0, Headcount: 1.0, SkillLevel: 'any', Purpose: '', BedID: 0, CropID: 0, VarietyID: 0, CropName: '', VarietyName: '', BedName: '', Priority: 1, IsComplete: format('%d/forecast/%d', .FarmID, .ForecastID) in DoneTaskKeys, ForecastSummary: .Summary, LastUpdate: now()}))"
// Workflow @xyz: value="TaskRows = concat(TaskSowRows, TaskBedPrepRows, TaskTransplantRows, TaskCoverRows, TaskUncoverRows, TaskWeedRows, TaskHarvestRows, TaskCleanRows, TaskForecastRows)"
// Workflow @xyz: value="FarmSiteRows = map(filter(table(Farm), .Latitude != 0 and .Longitude != 0), ({FarmSiteID: .FarmID, Origin: facility(), FarmID: .FarmID, Latitude: round(.Latitude * 2) / 2, Longitude: round(.Longitude * 2) / 2, BedCount: FarmBedCount(.FarmID), BedMetres: FarmBedMetres(.FarmID), LastUpdate: now()}))"
// Workflow @xyz: value="PlannedCropRows = map(SuccessionRows, ({PlannedCropID: .SuccessionID, Origin: facility(), FarmID: .FarmID, BedID: .BedID, CropID: .CropID, VarietyID: .VarietyID, CropName: .CropName, VarietyName: .VarietyName, PlantDate: .TransplantDate, PositionX: DemandBedPositionX(.DemandID, .SuccessionNumber - 1), PositionY: DemandBedPositionY(.DemandID, .SuccessionNumber - 1), SunAzimuth: sun_azimuth(FarmLatitude(.FarmID), FarmLongitude(.FarmID), .FirstHarvestDate), Covered: .Covered, HasBedConflict: .HasBedConflict, LastUpdate: now()}))"
// Workflow @xyz: value="MarketDemandKg = sum(table(Demand), .WeeklyKg)"
// Workflow @xyz: value="DemandPlanKg(id int) = sum(filter(SuccessionRows, .DemandID == id), .ExpectedWeeklyKg) / DemandSuccessionCount(id)"
// Workflow @xyz: value="DemandPlanRevenue(id int) = sum(filter(SuccessionRows, .DemandID == id), .ExpectedRevenue) / DemandSuccessionCount(id)"
// Workflow @xyz: value="MarketPlannedKg = sum(map(table(Demand), DemandPlanKg(.DemandID)))"
// Workflow @xyz: value="MarketFillRate = MarketPlannedKg / max(0.1, MarketDemandKg)"
// Workflow @xyz: value="MarketExpectedRevenue = sum(map(table(Demand), DemandPlanRevenue(.DemandID)))"
//
// The Saco-area seasonal calendar is a repeating 52-week curve. It is an estimate of
// seasonal availability, not observed harvest or market inventory. Week 53 maps to week 52.
// Weekly score rows are calculated locally from the editable seasonal windows, not mesh-shared.
// Workflow @xyz: value="CurrentISOYear = iso_year(now())"
// Workflow @xyz: value="WeeksInCurrentYear = iso_week(date(format('%d-12-28T12:00:00Z', CurrentISOYear)))"
// Workflow @xyz: value="AllyIDs = sort_by(map(table(Ally), .AllyID), #, false)"
// Workflow @xyz: value="SeasonWindowScore(start int, peak int, end int, week int, abundance float) = let w = min(week, 52); let span = (end - start + 52) % 52; let offset = (w - start + 52) % 52; let peakOffset = (peak - start + 52) % 52; offset <= span ? (offset <= peakOffset ? abundance * float(offset + 1) / float(peakOffset + 1) : abundance * float(span - offset + 1) / float(span - peakOffset + 1)) : 0.0"
// Workflow @xyz: value="SeasonScore(ally int, week int) = min(1.0, sum(map(filter(table(SeasonalWindow), .AllyID == ally), SeasonWindowScore(.StartWeek, .PeakWeek, .EndWeek, week, .Abundance))))"
// Workflow @xyz: value="AllySeasonScoreRows = flatten(map(AllyIDs, (let ally = #; map(range(1, WeeksInCurrentYear + 1, 1), ({AllyID: ally, ISOWeek: #, AvailabilityScore: SeasonScore(ally, #)})))))"
// Workflow @xyz: value="SeasonPoint(ally int, week int) = first(filter(AllySeasonScoreRows, .AllyID == ally and .ISOWeek == min(week, 52))).AvailabilityScore"
// Workflow @xyz: value="SeasonDelta(ally int, week int) = SeasonPoint(ally, week) - SeasonPoint(ally, week == 1 ? 52 : week - 1)"
// Workflow @xyz: value="SeasonWeights = let raw = map(range(4), exp(float(# - 3) / 2.0)); map(raw, # / sum(raw))"
// Workflow @xyz: value="SeasonMomentum(ally int, week int) = let w = min(week, 52); sum(map(range(4), SeasonWeights[#] * SeasonDelta(ally, ((w - 4 + # + 52) % 52) + 1)))"
type Workflow interface {
	Home() HomePage
}

// HomePage @ui: route="/grow", title="Grow | succession garden"
type HomePage interface {
	// Setup @ui: label="Set up a garden", icon="clipboard2-check", placement="nav"
	Setup() SetupPage
	// Almanac @ui: label="Seasonal almanac", icon="journal-richtext", placement="nav"
	Almanac() AlmanacPage
	// Today @ui: label="Today", icon="sunrise", placement="nav"
	Today() TodayPage
	// Plan @ui: label="Succession plan", icon="calendar3", placement="nav"
	Plan() PlanPage
	// Garden @ui: label="Garden", icon="grid-3x3", placement="nav"
	Garden() GardenPage
	// Market @ui: label="Market", icon="basket", placement="nav"
	Market() MarketPage
	// Region @ui: label="Region", icon="globe-americas", placement="nav"
	Region() RegionPage
	// Watch @ui: label="Watch", icon="watch", placement="nav"
	Watch() WatchPage
	// Admin @ui: label="Admin", icon="gear", placement="nav"
	Admin() AdminPage
	// SideMember @ui: label="Member", icon="people", placement="sidebar"
	SideMember() MembersPage
	// SideFarm @ui: label="Farm", icon="geo-alt", placement="sidebar"
	SideFarm() FarmsPage
	// SideFarmAnimal @ui: label="FarmAnimal", icon="piggy-bank", placement="sidebar"
	SideFarmAnimal() FarmAnimalsPage
	// SideBed @ui: label="Bed", icon="grid-3x3-gap", placement="sidebar"
	SideBed() BedsPage
	// SideBedRotation @ui: label="Bed rotation", icon="arrow-repeat", placement="sidebar"
	SideBedRotation() BedRotationsPage
	// SideGrowingStructure @ui: label="Growing structures", icon="house", placement="sidebar"
	SideGrowingStructure() GrowingStructuresPage
	// SideSoilWork @ui: label="Soil building", icon="flower2", placement="sidebar"
	SideSoilWork() SoilWorksPage
	// SideSeedVendor @ui: label="SeedVendor", icon="shop", placement="sidebar"
	SideSeedVendor() SeedVendorsPage
	// SideCropFamily @ui: label="CropFamily", icon="collection", placement="sidebar"
	SideCropFamily() CropFamiliesPage
	// SideCrop @ui: label="Crop", icon="flower1", placement="sidebar"
	SideCrop() CropsPage
	// SideVariety @ui: label="Variety", icon="tags", placement="sidebar"
	SideVariety() VarietiesPage
	// SideMarketOutlet @ui: label="Market outlets", icon="shop-window", placement="sidebar"
	SideMarketOutlet() MarketOutletsPage
	// SideDemand @ui: label="Demand", icon="graph-up-arrow", placement="sidebar"
	SideDemand() DemandsPage
	// SideForecast @ui: label="Forecast", icon="cloud-sun", placement="sidebar"
	SideForecast() ForecastsPage
	// SideSeedInventory @ui: label="SeedInventory", icon="box-seam", placement="sidebar"
	SideSeedInventory() SeedInventoriesPage
	// SideCropPlan @ui: label="CropPlan", icon="calendar2-check", placement="sidebar"
	SideCropPlan() CropPlansPage
	// SideSeeding @ui: label="Seeding", icon="droplet", placement="sidebar"
	SideSeeding() SeedingsPage
	// SideTransplant @ui: label="Transplant", icon="arrows-move", placement="sidebar"
	SideTransplant() TransplantsPage
	// SideHarvest @ui: label="Harvest", icon="basket2", placement="sidebar"
	SideHarvest() HarvestsPage
	// SideEquipment @ui: label="Equipment", icon="tools", placement="sidebar"
	SideEquipment() EquipmentPage
	// SideChore @ui: label="Chore", icon="clipboard2-check", placement="sidebar"
	SideChore() ChoresPage
	// SideEvent @ui: label="Event", icon="calendar-event", placement="sidebar"
	SideEvent() EventsPage
	// SideSeedExchange @ui: label="SeedExchange", icon="arrow-left-right", placement="sidebar"
	SideSeedExchange() SeedExchangesPage
	// SideRecipe @ui: label="Recipe", icon="journal-text", placement="sidebar"
	SideRecipe() RecipesPage
	// SideRecipeIngredient @ui: label="RecipeIngredient", icon="list-ul", placement="sidebar"
	SideRecipeIngredient() RecipeIngredientsPage
	// SidePantryDonation @ui: label="PantryDonation", icon="gift", placement="sidebar"
	SidePantryDonation() PantryDonationsPage
	// WhatGrowsBestHere @ui: label="What grows best here", icon="graph-up", placement="sidebar"
	WhatGrowsBestHere() WhatGrowsBestHerePage
	// SeedSwap @ui: label="Seed swap", icon="arrow-left-right", placement="sidebar"
	SeedSwap() SeedSwapPage
	// SideAlly @ui: label="Herbal & seasonal almanac", icon="flower3", placement="sidebar"
	SideAlly() AlliesPage
	// SideHerbTerm @ui: label="Herbal glossary", icon="book", placement="sidebar"
	SideHerbTerm() HerbTermsPage
	// SideAllyTerm @ui: label="Plant actions", icon="tags", placement="sidebar"
	SideAllyTerm() AllyTermsPage
	// SideAllyPreparation @ui: label="Preparations & kitchen notes", icon="journal-text", placement="sidebar"
	SideAllyPreparation() AllyPreparationsPage
	// SideSeasonalWindow @ui: label="Seasonal windows", icon="calendar-week", placement="sidebar"
	SideSeasonalWindow() SeasonalWindowsPage
	// Glossary @ui: label="Glossary", icon="book-half", placement="sidebar"
	Glossary() GlossaryPage
}

// AlmanacPage @ui: route="/grow/almanac", title="Saco seasonal almanac"
// AlmanacPage @xyz: value="CurrentISOWeek = iso_week(now())"
// AlmanacPage @xyz: value="AlmanacYear = iso_year(now())"
// AlmanacPage @xyz: value="AlmanacFarmID = len(table(Farm)) > 0 ? first(sort_by(table(Farm), .LastUpdate, true)).FarmID : 0"
// AlmanacPage @xyz: value="AlmanacLatitude = len(table(Farm)) > 0 ? first(filter(table(Farm), .FarmID == AlmanacFarmID)).Latitude : 0.0"
// AlmanacPage @xyz: value="AlmanacDayLength = day_length(AlmanacLatitude, now())"
// AlmanacPage @xyz: value="AlmanacPersephoneWindow = AlmanacDayLength < 10.0"
// AlmanacPage @xyz: value="AlmanacPersephoneHasStart = PersephoneStartOffset(AlmanacLatitude, now()) > 0"
// AlmanacPage @xyz: value="AlmanacPersephoneStart = PersephoneStart(AlmanacLatitude, now())"
// AlmanacPage @xyz: value="AlmanacPersephoneEndOffset = let offsets = filter(range(1, 367, 1), day_length(AlmanacLatitude, add_days(now(), #)) >= 10.0 and day_length(AlmanacLatitude, add_days(now(), # - 1)) < 10.0); len(offsets) > 0 ? min(offsets) : 0"
// AlmanacPage @xyz: value="AlmanacPersephoneHasEnd = AlmanacPersephoneEndOffset > 0"
// AlmanacPage @xyz: value="AlmanacPersephoneEnd = add_days(now(), AlmanacPersephoneEndOffset)"
// AlmanacPage @xyz: value="AlmanacGardenSuccessions = sort_by(filter(SuccessionRows, .FarmID == AlmanacFarmID and ((.FirstHarvestDate > now() and .FirstHarvestDate <= add_days(now(), 30)) or (.FirstHarvestDate <= now() and .LastHarvestDate >= now()))), .FirstHarvestDate, false)"
// AlmanacPage @xyz: value="GardenComingIn = filter(AlmanacGardenSuccessions, .FirstHarvestDate > now())"
// AlmanacPage @xyz: value="GardenAtPeak = filter(AlmanacGardenSuccessions, .FirstHarvestDate <= now() and .LastHarvestDate >= now())"
// AlmanacPage @xyz: value="GardenFading = filter(AlmanacGardenSuccessions, .LastHarvestDate >= now() and .LastHarvestDate <= add_days(now(), 14))"
// AlmanacPage @xyz: value="AlmanacRows = sort_by(map(AllyIDs, (let id = #; let ally = first(filter(table(Ally), .AllyID == id)); let score = SeasonScore(id, CurrentISOWeek); let delta = SeasonDelta(id, CurrentISOWeek); ({AllyID: id, Name: ally.CommonName, LatinName: ally.LatinName, Kind: ally.Kind, Score: score, Delta: delta, Momentum: SeasonMomentum(id, CurrentISOWeek), HarvestTiming: ally.HarvestTiming, Uses: ally.UsesSummary, Safety: ally.SafetyNotes}))), .Score, false)"
// AlmanacPage @xyz: value="ComingIn = filter(AlmanacRows, .Delta > 0.02 and .Score > 0.05)"
// AlmanacPage @xyz: value="AtPeak = filter(AlmanacRows, abs(.Delta) <= 0.02 and .Score > 0.05)"
// AlmanacPage @xyz: value="Fading = filter(AlmanacRows, .Delta < -0.02 and .Score > 0.05)"
// AlmanacPage @xyz: value="MarketPicks = filter(AlmanacRows, .Kind in ['vegetable', 'fruit'] and .Score > 0.05)"
// AlmanacPage @xyz: value="ForagePicks = filter(AlmanacRows, .Kind in ['wild_edible', 'mushroom'] and .Score > 0.05)"
type AlmanacPage interface {
	Home() HomePage
	Glossary() GlossaryPage
	Allies() AlliesPage
	// ViewAlly @ui: label="Read monograph", icon="flower3", placement="row"
	ViewAlly(AllyID AllyID) AllyPage
}

// AllyPage @ui: route="/grow/ally/{ally_id}", title="Plant monograph"
// AllyPage @xyz: guard="AllyID in AllyIDs", refuse="404:unknown plant id"
// AllyPage @xyz: value="SelectedAlly = first(filter(table(Ally), .AllyID == AllyID))"
// AllyPage @xyz: value="SelectedActions = sort_by(filter(table(AllyTerm), .AllyID == AllyID), .HerbTermID, false)"
// AllyPage @xyz: value="SelectedPreparations = filter(table(AllyPreparation), .AllyID == AllyID)"
// AllyPage @xyz: value="SelectedWeeks = map(filter(AllySeasonScoreRows, .AllyID == AllyID), ({ISOWeek: .ISOWeek, AvailabilityScore: .AvailabilityScore, Delta: SeasonDelta(.AllyID, .ISOWeek), Momentum: SeasonMomentum(.AllyID, .ISOWeek)}))"
type AllyPage interface {
	Home() HomePage
	Almanac() AlmanacPage
	Glossary() GlossaryPage
}

// GlossaryPage @ui: route="/grow/glossary", title="Herbal glossary"
// GlossaryPage @xyz: value="GlossaryTerms = sort_by(table(HerbTerm), .Name, false)"
type GlossaryPage interface {
	Home() HomePage
	Almanac() AlmanacPage
	HerbTerms() HerbTermsPage
}

// TodayPage @ui: route="/grow/today", title="Today on the farm"
// TodayPage @xyz: value="TodayFarmID = len(table(Farm)) > 0 ? first(sort_by(table(Farm), .LastUpdate, true)).FarmID : 0"
// TodayPage @xyz: value="DueTasks = sort_by(filter(TaskRows, .FarmID == TodayFarmID and not .IsComplete and .TargetDate >= add_days(now(), -7) and .TargetDate <= add_days(now(), 7)), .TargetDate, false)"
// TodayPage @xyz: value="OverdueTaskCount = count(filter(DueTasks, .TargetDate < now()), true)"
// TodayPage @xyz: value="TodayStart = DayStart(now())"
// TodayPage @xyz: value="TodayTaskCount = count(filter(DueTasks, .TargetDate >= TodayStart and .TargetDate < add_days(TodayStart, 1)), true)"
// TodayPage @xyz: value="ThisWeekTaskCount = len(DueTasks)"
type TodayPage interface {
	Home() HomePage
	Plan() PlanPage
	// OpenTask @ui: label="Complete task", icon="arrow-up-right", placement="row"
	OpenTask(TaskID TaskID) ChoreCreatePage
}

// ChoreCreatePage @ui: route="/chore/create/from-task/{task_id}", title="Complete scheduled work"
// ChoreCreatePage @xyz: guard="len(filter(TaskRows, .TaskID == TaskID and not .IsComplete)) == 1", refuse="404:scheduled task not found or already complete"
// ChoreCreatePage @xyz: value="SelectedTask = first(filter(TaskRows, .TaskID == TaskID))"
type ChoreCreatePage interface {
	Today() TodayPage
	// Done @ui: label="Mark work complete", icon="check2-circle", action="complete", placement="footer"
	// Done @xyz: guard="TaskKey != ''", refuse="400:scheduled task key is required"
	// Done @xyz: create="Chore(FarmID = Input.FarmID, MemberID = Input.MemberID, Title = Input.Title, Description = 'Completed from the Grow schedule', TaskKey = Input.TaskKey, TargetDate = Input.TargetDate, IsComplete = true, LastUpdate = now())"
	Done() TaskDonePage
}

// TaskDonePage @ui: route="/grow/task/done", title="Work recorded"
type TaskDonePage interface {
	Today() TodayPage
}

// PlanPage @ui: route="/grow/plan", title="Succession plan"
// PlanPage @xyz: value="PlannedSuccessions = sort_by(SuccessionRows, .TransplantDate, false)"
// PlanPage @xyz: value="PlanFarmID = len(table(Farm)) > 0 ? first(sort_by(table(Farm), .LastUpdate, true)).FarmID : 0"
// PlanPage @xyz: value="UpcomingPlanTasks = take(sort_by(filter(TaskRows, .FarmID == PlanFarmID and not .IsComplete), .TargetDate, false), 24)"
// PlanPage @xyz: value="PlanFarmName = len(table(Farm)) > 0 ? first(filter(table(Farm), .FarmID == PlanFarmID)).Name : 'Garden not set up yet'"
// PlanPage @xyz: value="PlanFarmBedCount = FarmBedCount(PlanFarmID)"
// PlanPage @xyz: value="PlanFarmBedMetres = FarmBedMetres(PlanFarmID)"
// PlanPage @xyz: value="PlanFarmNurseryTrays = len(table(Farm)) > 0 ? first(filter(table(Farm), .FarmID == PlanFarmID)).NurseryTrays : 0"
// PlanPage @xyz: value="PlanFarmRowCoverMetres = len(table(Farm)) > 0 ? first(filter(table(Farm), .FarmID == PlanFarmID)).RowCoverMetres : 0.0"
// PlanPage @xyz: value="PlanFarmCompostKg = len(table(Farm)) > 0 ? first(filter(table(Farm), .FarmID == PlanFarmID)).CompostKg : 0.0"
// PlanPage @xyz: value="PlanFarmSeedCount = sum(map(filter(table(Demand), .FarmID == PlanFarmID), DemandAvailableSeeds(.DemandID)))"
// PlanPage @xyz: value="PlanEquipmentRows = sort_by(filter(table(Equipment), .FarmID == PlanFarmID), .Name, false)"
// PlanPage @xyz: value="PlanEquipmentCount = sum(filter(table(Equipment), .FarmID == PlanFarmID), .Quantity)"
// PlanPage @xyz: value="PlanVolunteerCount = count(filter(table(Member), .Active and .FarmID == PlanFarmID), true)"
// PlanPage @xyz: value="PlanWeeklyVolunteerHours = sum(filter(table(Member), .Active and .FarmID == PlanFarmID), .WeeklyHours)"
// PlanPage @xyz: value="PlanDemandRows = map(sort_by(filter(table(Demand), .FarmID == PlanFarmID), .DemandID, false), (let d = #; ({DemandID: d.DemandID, CropName: d.Variety.Crop.Name, VarietyName: d.Variety.Name, Purpose: d.Purpose, WindowWeeks: DemandWindowWeeks(d.DemandID), TargetStartDate: DemandStartDate(d.DemandID), TargetEndDate: DemandEndDate(d.DemandID), WeeklyKg: d.WeeklyKg, TotalDesiredKg: DemandTotalDesiredKg(d.DemandID), SuccessionCount: count(filter(SuccessionRows, .DemandID == d.DemandID), true), SeedShortfall: DemandSeedShortfall(d.DemandID)})))"
// PlanPage @xyz: value="PlanFarmSuccessions = sort_by(filter(SuccessionRows, .FarmID == PlanFarmID), .TransplantDate, false)"
// PlanPage @xyz: value="PlanConflictRows = sort_by(filter(PlanFarmSuccessions, .HasBedConflict), .TransplantDate, false)"
// PlanPage @xyz: value="PlanBedShortfall = sum(map(PlanFarmSuccessions, .BedShortfall))"
// PlanPage @xyz: value="PlanSeedShortfall = sum(map(filter(table(Demand), .FarmID == PlanFarmID), DemandSeedShortfall(.DemandID)))"
// PlanPage @xyz: value="PlanNurseryShortfall = sum(map(PlanFarmSuccessions, .NurseryShortfall))"
// PlanPage @xyz: value="PlanCompostShortfall = max(0.0, sum(map(PlanFarmSuccessions, .RequiredCompostKg)) - (len(table(Farm)) > 0 ? first(filter(table(Farm), .FarmID == PlanFarmID)).CompostKg : 0.0))"
// PlanPage @xyz: value="PlanRowCoverShortfall = len(PlanFarmSuccessions) > 0 ? max(0.0, max(map(PlanFarmSuccessions, .RequiredRowCoverMetres)) - first(filter(table(Farm), .FarmID == PlanFarmID)).RowCoverMetres) : 0.0"
// PlanPage @xyz: value="PlanTotalDesiredKg = sum(map(filter(table(Demand), .FarmID == PlanFarmID), DemandTotalDesiredKg(.DemandID)))"
// PlanPage @xyz: value="PlanRequiredVolunteerHours = sum(filter(TaskRows, .FarmID == PlanFarmID), .EstHours)"
// PlanPage @xyz: value="PlanCoverageWeeks = len(PlanDemandRows) > 0 ? max(map(PlanDemandRows, .WindowWeeks)) : 1"
// PlanPage @xyz: value="PlanRequiredWeeklyVolunteerHours = PlanRequiredVolunteerHours / float(max(1, PlanCoverageWeeks))"
// PlanPage @xyz: value="PlanLaborShortfallHours = max(0.0, PlanRequiredWeeklyVolunteerHours - PlanWeeklyVolunteerHours)"
// PlanPage @xyz: value="PlanTaskCount = count(filter(TaskRows, .FarmID == PlanFarmID), true)"
type PlanPage interface {
	Home() HomePage
	Today() TodayPage
	Market() MarketPage
}

// GardenPage @ui: route="/grow/garden", title="Garden map and sunlight"
// GardenPage @xyz: value="GardenFarmID = len(table(Farm)) > 0 ? first(sort_by(table(Farm), .LastUpdate, true)).FarmID : 0"
// GardenPage @xyz: value="GardenLatitude = len(table(Farm)) > 0 ? first(filter(table(Farm), .FarmID == GardenFarmID)).Latitude : 0"
// GardenPage @xyz: value="GardenLongitude = len(table(Farm)) > 0 ? first(filter(table(Farm), .FarmID == GardenFarmID)).Longitude : 0"
// GardenPage @xyz: value="GardenYearStart = date(format('%d-01-01T12:00:00Z', year(now())))"
// GardenPage @xyz: value="GardenBeds = sort_by(filter(table(Bed), .FarmID == GardenFarmID), .BedID, false)"
// GardenPage @xyz: value="GardenSuccessions = sort_by(filter(SuccessionRows, .FarmID == GardenFarmID and .TransplantDate <= add_days(now(), 365) and .BedClearDate >= add_days(now(), -365)), .TransplantDate, false)"
// GardenPage @xyz: value="GardenRotationWarnings = filter(GardenSuccessions, .RotationConflict)"
// GardenPage @xyz: value="GardenDateConflicts = filter(GardenSuccessions, .DateOverlap)"
// GardenPage @xyz: value="GardenCurrentDayLength = day_length(GardenLatitude, now())"
// GardenPage @xyz: value="GardenPersephoneWindow = GardenCurrentDayLength < 10.0"
// GardenPage @xyz: value="GardenSunPath = map(range(365), ({Day: #index + 1, Hours: day_length(GardenLatitude, add_days(GardenYearStart, #)), Azimuth: sun_azimuth(GardenLatitude, GardenLongitude, add_days(GardenYearStart, #)), Elevation: sun_elevation(GardenLatitude, GardenLongitude, add_days(GardenYearStart, #))}))"
type GardenPage interface {
	Home() HomePage
	Plan() PlanPage
}

// MarketPage @ui: route="/grow/market", title="Market demand and supply"
// MarketPage @xyz: value="MarketDemandRows = map(sort_by(table(Demand), .StartWeek, false), ({Outlet: .MarketOutlet.Name, Variety: .Variety.Name, StartWeek: .StartWeek, EndWeek: .EndWeek, WeeklyKg: .WeeklyKg, PlannedKg: DemandPlanKg(.DemandID), Revenue: DemandPlanRevenue(.DemandID)}))"
// MarketPage @xyz: value="FillPercent = round(MarketFillRate * 100)"
// MarketPage @xyz: value="UnfilledKg = max(0, MarketDemandKg - MarketPlannedKg)"
type MarketPage interface {
	Home() HomePage
	Plan() PlanPage
}

// RegionPage @ui: route="/grow/region", title="Regional growing map"
// RegionPage @xyz: value="RegionalCropCount(origin string, farm int) = len(filter(table(PlannedCrop), .Origin == origin and .FarmID == farm))"
// RegionPage @xyz: value="RegionalHarvestKg(origin string, farm int) = sum(filter(table(HarvestFarmVariety), .Origin == origin and .FarmID == farm), .Weight)"
// RegionPage @xyz: value="MapSites = map(table(FarmSite), ({Origin: .Origin, FarmID: .FarmID, Latitude: .Latitude, Longitude: .Longitude, MapX: 180 + .Longitude, MapY: 90 - .Latitude, BedCount: .BedCount, BedMetres: .BedMetres, PlannedCrops: RegionalCropCount(.Origin, .FarmID), HarvestKg: RegionalHarvestKg(.Origin, .FarmID)}))"
// RegionPage @xyz: value="MappedCrops = sort_by(table(PlannedCrop), .PlantDate, false)"
// RegionPage @xyz: value="RegionalBenchmarks = table(VarietyBenchmark)"
type RegionPage interface {
	Home() HomePage
	WhatGrowsBestHere() WhatGrowsBestHerePage
	SeedSwap() SeedSwapPage
}

// WatchPage @ui: route="/grow/watch", title="Grow watch"
// WatchPage @xyz: value="WatchTasks = take(sort_by(filter(TaskRows, not .IsComplete), .TargetDate, false), 3)"
// WatchPage @xyz: value="WatchDueCount = count(filter(TaskRows, not .IsComplete and .TargetDate >= DayStart(now()) and .TargetDate < add_days(DayStart(now()), 1)), true)"
type WatchPage interface {
	Home() HomePage
	Today() TodayPage
}

// SetupPage @ui: route="/grow/setup", title="Set up your garden"
// SetupPage @xyz: value="SetupFarms = sort_by(table(Farm), .FarmID, true)"
// SetupPage @xyz: value="SetupYear = iso_year(now())"
type SetupPage interface {
	Home() HomePage
	// Continue @ui: label="Continue setup", icon="arrow-right-circle", placement="row"
	Continue(FarmID) SetupPlacePage
	// CreateGarden @ui: label="Create garden", icon="plus-circle", action="register", entity="farm"
	// CreateGarden @xyz: guard="Input.Name != ''", refuse="400:enter a garden name"
	// CreateGarden @xyz: guard="Input.Location != ''", refuse="400:enter a town or region"
	// CreateGarden @xyz: guard="Input.Latitude >= -90 and Input.Latitude <= 90", refuse="400:latitude must be between -90 and 90"
	// CreateGarden @xyz: guard="Input.Longitude >= -180 and Input.Longitude <= 180", refuse="400:longitude must be between -180 and 180"
	// CreateGarden @xyz: create="Farm(MemberID = 0, Name = Input.Name, Location = Input.Location, Latitude = Input.Latitude, Longitude = Input.Longitude, PlanMargin = 1.15, NurseryTrays = 0, RowCoverMetres = 0.0, CompostKg = 0.0, ResetBufferDays = 7, FirstFrostDate = Input.FirstFrostDate, LastFrostDate = Input.LastFrostDate, LastUpdate = now())"
	CreateGarden() SetupPage
}

// SetupPlacePage @ui: route="/grow/setup/{farm_id}/place", title="Garden place and climate"
// SetupPlacePage @xyz: guard="len(filter(table(Farm), .FarmID == FarmID)) == 1", refuse="404:garden not found"
type SetupPlacePage interface {
	Farm() Farm
	Home() HomePage
	Setup() SetupPage
	// SavePlace @ui: label="Save place and climate", icon="check2-circle", action="save_place", entity="farm"
	// SavePlace @xyz: guard="Input.Latitude >= -90 and Input.Latitude <= 90", refuse="400:latitude must be between -90 and 90"
	// SavePlace @xyz: guard="Input.Longitude >= -180 and Input.Longitude <= 180", refuse="400:longitude must be between -180 and 180"
	// SavePlace @xyz: set="Location = Input.Location; Latitude = Input.Latitude; Longitude = Input.Longitude; FirstFrostDate = Input.FirstFrostDate; LastFrostDate = Input.LastFrostDate; PlanMargin = Input.PlanMargin; LastUpdate = now()"
	SavePlace(FarmID) SetupPlacePage
	Beds(FarmID) SetupBedsPage
}

// SetupBedsPage @ui: route="/grow/setup/{farm_id}/beds", title="Garden beds"
// SetupBedsPage @xyz: guard="len(filter(table(Farm), .FarmID == FarmID)) == 1", refuse="404:garden not found"
// SetupBedsPage @xyz: value="SetupBedRows = sort_by(filter(table(Bed), .FarmID == FarmID), .BedID, false)"
// SetupBedsPage @xyz: value="SetupBedCount = len(SetupBedRows)"
type SetupBedsPage interface {
	Farm() Farm
	Home() HomePage
	Place(FarmID) SetupPlacePage
	// AddBed @ui: label="Add this bed", icon="plus-circle", action="add", entity="bed"
	// AddBed @xyz: guard="Input.Name != ''", refuse="400:enter a bed name"
	// AddBed @xyz: guard="Input.BedLength > 0", refuse="400:bed length must be greater than zero"
	// AddBed @xyz: guard="Input.BedWidth > 0", refuse="400:bed width must be greater than zero"
	// AddBed @xyz: create="Bed(FarmID = Input.FarmID, Name = Input.Name, BedLength = Input.BedLength, BedWidth = Input.BedWidth, PositionX = Input.PositionX, PositionY = Input.PositionY, Orientation = Input.Orientation, LastUpdate = now())"
	AddBed(FarmID) SetupBedsPage
	Next(FarmID) SetupSuppliesPage
}

// SetupSuppliesPage @ui: route="/grow/setup/{farm_id}/supplies", title="Garden supplies"
// SetupSuppliesPage @xyz: guard="len(filter(table(Farm), .FarmID == FarmID)) == 1", refuse="404:garden not found"
type SetupSuppliesPage interface {
	Farm() Farm
	Home() HomePage
	Beds(FarmID) SetupBedsPage
	// SaveSupplies @ui: label="Save available supplies", icon="check2-circle", action="save_supplies", entity="farm"
	// SaveSupplies @xyz: guard="Input.NurseryTrays >= 0 and Input.RowCoverMetres >= 0 and Input.CompostKg >= 0 and Input.ResetBufferDays >= 0", refuse="400:supply amounts and bed reset days cannot be negative"
	// SaveSupplies @xyz: set="NurseryTrays = Input.NurseryTrays; RowCoverMetres = Input.RowCoverMetres; CompostKg = Input.CompostKg; ResetBufferDays = Input.ResetBufferDays; LastUpdate = now()"
	SaveSupplies(FarmID) SetupSuppliesPage
	Next(FarmID) SetupToolsPage
}

// SetupToolsPage @ui: route="/grow/setup/{farm_id}/tools", title="Garden tools"
// SetupToolsPage @xyz: guard="len(filter(table(Farm), .FarmID == FarmID)) == 1", refuse="404:garden not found"
// SetupToolsPage @xyz: value="SetupEquipmentRows = sort_by(filter(table(Equipment), .FarmID == FarmID), .Name, false)"
type SetupToolsPage interface {
	Farm() Farm
	Home() HomePage
	Supplies(FarmID) SetupSuppliesPage
	// AddTool @ui: label="Add this tool", icon="plus-circle", action="add", entity="equipment"
	// AddTool @xyz: guard="Input.Name != ''", refuse="400:enter a tool name"
	// AddTool @xyz: guard="Input.Quantity >= 1", refuse="400:tool quantity must be at least one"
	// AddTool @xyz: create="Equipment(FarmID = Input.FarmID, Name = Input.Name, Description = Input.Description, Quantity = Input.Quantity, LastUpdate = now())"
	AddTool(FarmID) SetupToolsPage
	Next(FarmID) SetupSeedsPage
}

// SetupSeedsPage @ui: route="/grow/setup/{farm_id}/seeds", title="Seeds on hand"
// SetupSeedsPage @xyz: guard="len(filter(table(Farm), .FarmID == FarmID)) == 1", refuse="404:garden not found"
// SetupSeedsPage @xyz: value="SetupSeedRows = sort_by(table(SeedInventory), .SeedInventoryID, false)"
// SetupSeedsPage @xyz: value="SetupVarieties = sort_by(table(Variety), .VarietyID, false)"
type SetupSeedsPage interface {
	Farm() Farm
	Home() HomePage
	Tools(FarmID) SetupToolsPage
	// AddSeeds @ui: label="Add seed lot", icon="plus-circle", action="add", entity="seed_inventory"
	// AddSeeds @xyz: guard="Input.VarietyID > 0", refuse="400:choose a variety"
	// AddSeeds @xyz: guard="Input.LotNumber != ''", refuse="400:enter a seed lot or packet label"
	// AddSeeds @xyz: guard="Input.Quantity >= 0", refuse="400:seed quantity cannot be negative"
	// AddSeeds @xyz: create="SeedInventory(VarietyID = Input.VarietyID, LotNumber = Input.LotNumber, Quantity = Input.Quantity, LastUpdate = now())"
	AddSeeds(FarmID) SetupSeedsPage
	Next(FarmID) SetupPeoplePage
}

// SetupPeoplePage @ui: route="/grow/setup/{farm_id}/people", title="Garden people"
// SetupPeoplePage @xyz: guard="len(filter(table(Farm), .FarmID == FarmID)) == 1", refuse="404:garden not found"
// SetupPeoplePage @xyz: value="SetupPeopleRows = sort_by(filter(table(Member), .Active and .FarmID == FarmID), .MemberID, false)"
// SetupPeoplePage @xyz: value="SetupPeopleHours = sum(SetupPeopleRows, .WeeklyHours)"
type SetupPeoplePage interface {
	Farm() Farm
	Home() HomePage
	Seeds(FarmID) SetupSeedsPage
	// AddVolunteer @ui: label="Add volunteer", icon="person-plus", action="add", entity="member"
	// AddVolunteer @xyz: guard="Input.FirstName != '' and Input.Email != ''", refuse="400:enter a first name and email address"
	// AddVolunteer @xyz: guard="Input.SkillLevel == 'any' or Input.SkillLevel == 'guided' or Input.SkillLevel == 'experienced'", refuse="400:choose a supported experience level"
	// AddVolunteer @xyz: guard="Input.WeeklyHours >= 0", refuse="400:weekly hours cannot be negative"
	// AddVolunteer @xyz: create="Member(FirstName = Input.FirstName, LastName = Input.LastName, Email = Input.Email, Username = Input.Email, Password = '', Active = true, FarmID = Input.FarmID, SkillLevel = Input.SkillLevel, WeeklyHours = Input.WeeklyHours, LastUpdate = now())"
	AddVolunteer(FarmID) SetupPeoplePage
	Next(FarmID) SetupGoalsPage
}

// SetupGoalsPage @ui: route="/grow/setup/{farm_id}/goals", title="What the garden will grow"
// SetupGoalsPage @xyz: guard="len(filter(table(Farm), .FarmID == FarmID)) == 1", refuse="404:garden not found"
// SetupGoalsPage @xyz: value="SetupDemandRows = sort_by(filter(table(Demand), .FarmID == FarmID), .DemandID, false)"
// SetupGoalsPage @xyz: value="SetupGoalVarieties = sort_by(table(Variety), .VarietyID, false)"
// SetupGoalsPage @xyz: value="SetupGoalOutlets = sort_by(table(MarketOutlet), .MarketOutletID, false)"
// SetupGoalsPage @xyz: value="SetupGoalYear = iso_year(now())"
type SetupGoalsPage interface {
	Farm() Farm
	Home() HomePage
	People(FarmID) SetupPeoplePage
	// AddGoal @ui: label="Add food goal", icon="plus-circle", action="add", entity="demand"
	// AddGoal @xyz: guard="Input.VarietyID > 0", refuse="400:choose a crop variety"
	// AddGoal @xyz: guard="Input.StartWeek >= 1 and Input.StartWeek <= 53 and Input.EndWeek >= 1 and Input.EndWeek <= 53", refuse="400:harvest weeks must be between 1 and 53"
	// AddGoal @xyz: guard="Input.WeeklyKg > 0", refuse="400:weekly amount must be greater than zero"
	// AddGoal @xyz: guard="Input.Purpose == 'household' or Input.Purpose == 'pantry' or Input.Purpose == 'community' or Input.Purpose == 'market'", refuse="400:choose a food goal"
	// AddGoal @xyz: create="Demand(FarmID = Input.FarmID, MarketOutletID = Input.MarketOutletID, VarietyID = Input.VarietyID, Year = Input.Year, StartWeek = Input.StartWeek, EndWeek = Input.EndWeek, WeeklyKg = Input.WeeklyKg, Purpose = Input.Purpose, PricePerKg = Input.PricePerKg, LastUpdate = now())"
	AddGoal(FarmID) SetupGoalsPage
	Next(FarmID) SetupReviewPage
}

// SetupReviewPage @ui: route="/grow/setup/{farm_id}/review", title="Garden setup review"
// SetupReviewPage @xyz: guard="len(filter(table(Farm), .FarmID == FarmID)) == 1", refuse="404:garden not found"
// SetupReviewPage @xyz: value="SetupReviewBedCount = len(filter(table(Bed), .FarmID == FarmID))"
// SetupReviewPage @xyz: value="SetupReviewToolCount = len(filter(table(Equipment), .FarmID == FarmID))"
// SetupReviewPage @xyz: value="SetupReviewSeedCount = len(table(SeedInventory))"
// SetupReviewPage @xyz: value="SetupReviewPeopleCount = count(filter(table(Member), .Active and .FarmID == FarmID), true)"
// SetupReviewPage @xyz: value="SetupReviewGoalCount = len(filter(table(Demand), .FarmID == FarmID))"
// SetupReviewPage @xyz: value="SetupReviewWeeklyHours = sum(filter(table(Member), .Active and .FarmID == FarmID), .WeeklyHours)"
type SetupReviewPage interface {
	Farm() Farm
	Home() HomePage
	Place(FarmID) SetupPlacePage
	Beds(FarmID) SetupBedsPage
	Supplies(FarmID) SetupSuppliesPage
	Tools(FarmID) SetupToolsPage
	Seeds(FarmID) SetupSeedsPage
	People(FarmID) SetupPeoplePage
	Goals(FarmID) SetupGoalsPage
	Plan() PlanPage
	Today() TodayPage
	Garden() GardenPage
}

// AdminPage @ui: route="/grow/admin", title="Farm records and settings"
type AdminPage interface {
	Home() HomePage
	// SetupWizard @ui: label="Guided garden setup", icon="clipboard2-check", placement="nav"
	SetupWizard() SetupPage
	// Farms @ui: label="Farms", icon="geo-alt", placement="nav"
	Farms() FarmsPage
	// Beds @ui: label="Beds and rotations", icon="grid-3x3-gap", placement="nav"
	Beds() BedsPage
	// Varieties @ui: label="Varieties", icon="tags", placement="nav"
	Varieties() VarietiesPage
	// Demand @ui: label="Market demand", icon="graph-up-arrow", placement="nav"
	Demands() DemandsPage
	// Market outlets @ui: label="Market outlets", icon="shop-window", placement="nav"
	MarketOutlets() MarketOutletsPage
	// Forecast @ui: label="Forecast", icon="cloud-sun", placement="nav"
	Forecasts() ForecastsPage
	// Crop plans @ui: label="Crop plans", icon="calendar2-check", placement="nav"
	CropPlans() CropPlansPage
	// Harvest @ui: label="Harvest records", icon="basket2", placement="nav"
	Harvests() HarvestsPage
	// Chores @ui: label="Completed work", icon="clipboard2-check", placement="nav"
	Chores() ChoresPage
}

// The catalog: the types' own list pages.

// MarketOutletsPage @ui: route="/market_outlet", title="Market outlets"
type MarketOutletsPage interface {
	MarketOutlets() []MarketOutlet
}

// DemandsPage @ui: route="/demand", title="Market demand records"
type DemandsPage interface {
	Demands() []Demand
}

// ForecastsPage @ui: route="/forecast", title="Weather forecasts"
type ForecastsPage interface {
	Forecasts() []Forecast
}

// MembersPage @ui: route="/member", title="Member"
type MembersPage interface {
	Members() []Member
}

// FarmsPage @ui: route="/farm", title="Farm"
type FarmsPage interface {
	Farms() []Farm
}

// FarmAnimalsPage @ui: route="/farm_animal", title="FarmAnimal"
type FarmAnimalsPage interface {
	FarmAnimals() []FarmAnimal
}

// BedsPage @ui: route="/bed", title="Bed"
type BedsPage interface {
	Beds() []Bed
}

// BedRotationsPage @ui: route="/bed_rotation", title="Bed rotation"
type BedRotationsPage interface {
	BedRotations() []BedRotation
}

// GrowingStructuresPage @ui: route="/growing_structure", title="Growing structures"
type GrowingStructuresPage interface {
	GrowingStructures() []GrowingStructure
}

// SoilWorksPage @ui: route="/soil_work", title="Soil building"
type SoilWorksPage interface {
	SoilWorks() []SoilWork
}

// SeedVendorsPage @ui: route="/seed_vendor", title="SeedVendor"
type SeedVendorsPage interface {
	SeedVendors() []SeedVendor
}

// CropFamiliesPage @ui: route="/crop_family", title="CropFamily"
type CropFamiliesPage interface {
	CropFamilies() []CropFamily
}

// CropsPage @ui: route="/crop", title="Crop"
type CropsPage interface {
	Crops() []Crop
}

// VarietiesPage @ui: route="/variety", title="Variety"
type VarietiesPage interface {
	Varieties() []Variety
}

// SeedInventoriesPage @ui: route="/seed_inventory", title="SeedInventory"
type SeedInventoriesPage interface {
	SeedInventories() []SeedInventory
}

// CropPlansPage @ui: route="/crop_plan", title="CropPlan"
type CropPlansPage interface {
	CropPlans() []CropPlan
}

// SeedingsPage @ui: route="/seeding", title="Seeding"
type SeedingsPage interface {
	Seedings() []Seeding
}

// TransplantsPage @ui: route="/transplant", title="Transplant"
type TransplantsPage interface {
	Transplants() []Transplant
}

// HarvestsPage @ui: route="/harvest", title="Harvest"
type HarvestsPage interface {
	Harvests() []Harvest
}

// EquipmentPage @ui: route="/equipment", title="Equipment"
type EquipmentPage interface {
	Equipment() []Equipment
}

// ChoresPage @ui: route="/chore", title="Chore"
type ChoresPage interface {
	Chores() []Chore
}

// EventsPage @ui: route="/event", title="Event"
type EventsPage interface {
	Events() []Event
}

// SeedExchangesPage @ui: route="/seed_exchange", title="SeedExchange"
type SeedExchangesPage interface {
	SeedExchanges() []SeedExchange
}

// RecipesPage @ui: route="/recipe", title="Recipe"
type RecipesPage interface {
	Recipes() []Recipe
}

// RecipeIngredientsPage @ui: route="/recipe_ingredient", title="RecipeIngredient"
type RecipeIngredientsPage interface {
	RecipeIngredients() []RecipeIngredient
}

// PantryDonationsPage @ui: route="/pantry_donation", title="PantryDonation"
type PantryDonationsPage interface {
	PantryDonations() []PantryDonation
}

// AlliesPage @ui: route="/ally", title="Herbal and seasonal allies"
type AlliesPage interface {
	Allies() []Ally
	// ViewAlly @ui: label="Read monograph", icon="flower3", placement="row"
	ViewAlly(AllyID AllyID) AllyPage
}

// HerbTermsPage @ui: route="/herb_term", title="Herbal glossary terms"
type HerbTermsPage interface {
	HerbTerms() []HerbTerm
}

// AllyTermsPage @ui: route="/ally_term", title="Plant actions"
type AllyTermsPage interface {
	AllyTerms() []AllyTerm
}

// AllyPreparationsPage @ui: route="/ally_preparation", title="Preparations and kitchen notes"
type AllyPreparationsPage interface {
	AllyPreparations() []AllyPreparation
}

// SeasonalWindowsPage @ui: route="/seasonal_window", title="Seasonal windows"
type SeasonalWindowsPage interface {
	SeasonalWindows() []SeasonalWindow
}


// WhatGrowsBestHerePage @ui: route="/grow/what-grows-best-here", title="What grows best here"
// WhatGrowsBestHerePage @xyz: value="PublishedWindows = table(RegionalWindow)"
// WhatGrowsBestHerePage @xyz: value="PublishedBenchmarks = table(VarietyBenchmark)"
// WhatGrowsBestHerePage @xyz: value="LocalHarvestWeeks = sort_by(table(HarvestWeek), .ISOWeek, true)"
type WhatGrowsBestHerePage interface {
	Home() HomePage
	SeedSwap() SeedSwapPage
}

// SeedSwapPage @ui: route="/grow/seed-swap", title="Seed swap"
// SeedSwapPage @xyz: value="Offers = sort_by(table(SeedExchange), .OfferDate, true)"
// SeedSwapPage @xyz: value="SharedRecipes = sort_by(table(Recipe), .Name, false)"
type SeedSwapPage interface {
	Home() HomePage
	WhatGrowsBestHere() WhatGrowsBestHerePage
}
