// Package data holds the embedded HS-code / tariff dataset used by the
// tariff calculation engine. Rates reflect China's published Most-Favored-Nation
// (MFN) import duty, VAT, and consumption-tax rates for common import
// categories. They are provided for reference and estimation only — actual
// duties are determined by China Customs at the time of declaration.
package data

// HsCode is a single tariff line in the dataset.
type HsCode struct {
	Code           string  `json:"code"`
	Description    string  `json:"description"`
	DescriptionEn  string  `json:"description_en"`
	Category       string  `json:"category"`
	CategoryEn     string  `json:"category_en"`
	DutyRate       float64 `json:"duty_rate"`       // MFN ad-valorem duty, e.g. 0.15 = 15%
	VATRate        float64 `json:"vat_rate"`        // import VAT, e.g. 0.13 = 13%
	ConsumptionTax float64 `json:"consumption_tax"` // consumption tax, 0 if N/A
	Unit           string  `json:"unit"`            // accounting unit: 件/kg/辆/升...
	Note           string  `json:"note"`
}

// Dataset is the curated list of common China-import HS lines.
// Rates are indicative MFN values compiled from publicly available tariff
// schedules; verify against China Customs for official figures.
var Dataset = []HsCode{
	// ===== Electronics 电子 =====
	{"8517.13.00", "智能手机", "Smartphones", "electronics", "Electronics", 0.0, 0.13, 0.0, "台", "暂定零关税"},
	{"8517.12.00", "电话机(蜂窝/无线)", "Telephones (cellular/wireless)", "electronics", "Electronics", 0.0, 0.13, 0.0, "台", ""},
	{"8471.30.00", "便携式电脑(笔记本/平板)", "Portable computers (laptop/tablet)", "electronics", "Electronics", 0.0, 0.13, 0.0, "台", "暂定零关税"},
	{"8528.72.00", "液晶电视机", "LCD televisions", "electronics", "Electronics", 0.15, 0.13, 0.0, "台", ""},
	{"8525.89.00", "数码相机", "Digital cameras", "electronics", "Electronics", 0.0, 0.13, 0.0, "台", "暂定零关税"},
	{"8518.30.00", "耳机及头戴送受话器", "Headphones & headsets", "electronics", "Electronics", 0.0, 0.13, 0.0, "个", ""},
	{"8504.40.99", "电源适配器/充电器", "Power adapters / chargers", "electronics", "Electronics", 0.0, 0.13, 0.0, "个", ""},
	{"8544.42.00", "有线电缆(带接头)", "Electric cables with connectors", "electronics", "Electronics", 0.0, 0.13, 0.0, "kg", ""},

	// ===== Food & Beverage 食品 =====
	{"2101.11.00", "咖啡(浓缩/速溶)", "Coffee (concentrated/instant)", "food", "Food & Beverage", 0.08, 0.13, 0.0, "kg", ""},
	{"1801.00.00", "可可豆(生/焙炒)", "Cocoa beans (raw/roasted)", "food", "Food & Beverage", 0.08, 0.13, 0.0, "kg", ""},
	{"0901.21.00", "咖啡豆(已焙/去咖啡因)", "Coffee beans (roasted/decaf)", "food", "Food & Beverage", 0.10, 0.13, 0.0, "kg", ""},
	{"2204.21.00", "葡萄酒(瓶装≤2L)", "Wine (bottled ≤2L)", "food", "Food & Beverage", 0.14, 0.13, 0.10, "升", "高档消费品"},
	{"2203.00.00", "啤酒(麦芽酿造)", "Beer (malt brewed)", "food", "Food & Beverage", 0.0, 0.13, 0.25, "升", "消费税从量,此为从价近似"},
	{"2208.30.00", "威士忌酒", "Whisky", "food", "Food & Beverage", 0.10, 0.13, 0.20, "升", "高档消费品"},
	{"0803.90.00", "香蕉(鲜)", "Bananas (fresh)", "food", "Food & Beverage", 0.10, 0.09, 0.0, "kg", "农产品9% VAT"},
	{"0203.19.00", "猪肉(鲜/冷)", "Pork (fresh/chilled)", "food", "Food & Beverage", 0.12, 0.09, 0.0, "kg", "农产品9% VAT"},
	{"0402.21.00", "奶粉(未加糖≤1.5%脂肪)", "Milk powder (≤1.5% fat)", "food", "Food & Beverage", 0.10, 0.09, 0.0, "kg", ""},

	// ===== Cosmetics 化妆品 =====
	{"3304.99.00", "护肤品(其他)", "Skincare products (other)", "cosmetics", "Cosmetics", 0.01, 0.13, 0.15, "瓶", "高档化妆品"},
	{"3304.10.00", "唇用化妆品(口红)", "Lip cosmetics (lipstick)", "cosmetics", "Cosmetics", 0.05, 0.13, 0.15, "支", "高档化妆品"},
	{"3303.00.10", "香水及花露水", "Perfumes & toilet waters", "cosmetics", "Cosmetics", 0.03, 0.13, 0.15, "瓶", "高档化妆品"},
	{"3305.10.00", "洗发剂(香波)", "Shampoos", "cosmetics", "Cosmetics", 0.03, 0.13, 0.0, "瓶", "普通日化无消费税"},

	// ===== Apparel & Textiles 服装纺织 =====
	{"6109.10.00", "棉制T恤衫/汗衫", "Cotton T-shirts & singlets", "apparel", "Apparel & Textiles", 0.06, 0.13, 0.0, "件", ""},
	{"6203.42.00", "棉制男式长裤", "Men's cotton trousers", "apparel", "Apparel & Textiles", 0.06, 0.13, 0.0, "条", ""},
	{"6204.42.00", "棉制女式连衣裙", "Women's cotton dresses", "apparel", "Apparel & Textiles", 0.06, 0.13, 0.0, "件", ""},
	{"6110.20.00", "棉制针织套头衫", "Cotton knit pullovers", "apparel", "Apparel & Textiles", 0.06, 0.13, 0.0, "件", ""},
	{"6403.99.00", "皮鞋(其他皮革鞋面)", "Leather shoes (other uppers)", "apparel", "Apparel & Textiles", 0.08, 0.13, 0.0, "双", ""},

	// ===== Vehicles & Parts 汽车 =====
	{"8703.23.00", "小轿车(1.5L<排量≤3L)", "Passenger cars (1.5L<engine≤3L)", "vehicle", "Vehicles & Parts", 0.15, 0.13, 0.03, "辆", ""},
	{"8703.24.00", "小轿车(排量>3L)", "Passenger cars (engine>3L)", "vehicle", "Vehicles & Parts", 0.15, 0.13, 0.25, "辆", "大排量高消费税"},
	{"8703.22.00", "小轿车(1L<排量≤1.5L)", "Passenger cars (1L<engine≤1.5L)", "vehicle", "Vehicles & Parts", 0.15, 0.13, 0.01, "辆", "小排量低消费税"},
	{"8704.21.00", "柴油货车(总重≤5吨)", "Diesel trucks (≤5t GVW)", "vehicle", "Vehicles & Parts", 0.15, 0.13, 0.0, "辆", ""},
	{"8711.20.00", "摩托车(50ml<排量≤250ml)", "Motorcycles (50ml<engine≤250ml)", "vehicle", "Vehicles & Parts", 0.30, 0.13, 0.03, "辆", ""},
	{"8708.29.00", "汽车零部件(车身件)", "Auto parts (body parts)", "vehicle", "Vehicles & Parts", 0.06, 0.13, 0.0, "kg", ""},

	// ===== Machinery & Industrial 机械工业 =====
	{"8443.32.00", "打印机(激光/喷墨)", "Printers (laser/inkjet)", "machinery", "Machinery & Industrial", 0.0, 0.13, 0.0, "台", "暂定零关税"},
	{"8471.50.00", "微型计算机处理部件", "Microcomputer processing units", "machinery", "Machinery & Industrial", 0.0, 0.13, 0.0, "台", ""},
	{"8415.10.00", "空调器(整机)", "Air conditioners (complete units)", "machinery", "Machinery & Industrial", 0.10, 0.13, 0.0, "台", ""},
	{"8418.10.00", "冷藏冷冻箱(家用)", "Refrigerators-freezers (household)", "machinery", "Machinery & Industrial", 0.10, 0.13, 0.0, "台", ""},
	{"8501.10.00", "微型电动机(<37.5W)", "Micro electric motors (<37.5W)", "machinery", "Machinery & Industrial", 0.12, 0.13, 0.0, "台", ""},
	{"7308.30.00", "钢铁结构体(门窗框架)", "Steel structures (door/window frames)", "machinery", "Machinery & Industrial", 0.09, 0.13, 0.0, "kg", ""},

	// ===== Chemicals & Daily Goods 化工日用 =====
	{"3401.11.00", "香皂(盥洗用)", "Toilet soap", "daily", "Daily Goods", 0.05, 0.13, 0.0, "块", ""},
	{"3402.50.00", "家用清洁剂", "Household cleaning agents", "daily", "Daily Goods", 0.06, 0.13, 0.0, "瓶", ""},
	{"3924.10.00", "塑料餐具及厨具", "Plastic tableware & kitchenware", "daily", "Daily Goods", 0.06, 0.13, 0.0, "kg", ""},
	{"4818.10.00", "卫生纸及纸巾", "Toilet paper & tissues", "daily", "Daily Goods", 0.05, 0.13, 0.0, "kg", ""},
	{"2710.12.30", "汽油(车用)", "Motor gasoline", "chemicals", "Chemicals", 0.01, 0.13, 0.0, "升", "税率随政策调整"},
	{"2710.19.19", "柴油(其他)", "Diesel fuel (other)", "chemicals", "Chemicals", 0.01, 0.13, 0.0, "升", ""},
	{"3901.10.00", "初级形状聚乙烯", "Polyethylene (primary form)", "chemicals", "Chemicals", 0.065, 0.13, 0.0, "kg", ""},
	{"3204.11.00", "有机合成染料", "Synthetic organic dyes", "chemicals", "Chemicals", 0.06, 0.13, 0.0, "kg", ""},
}

// Categories returns the distinct category set for UI grouping.
func Categories() []string {
	seen := map[string]bool{}
	out := []string{}
	for _, h := range Dataset {
		if !seen[h.Category] {
			seen[h.Category] = true
			out = append(out, h.Category)
		}
	}
	return out
}

// FindByCode returns the HsCode matching the given code (exact match), or nil.
func FindByCode(code string) *HsCode {
	for i := range Dataset {
		if Dataset[i].Code == code {
			return &Dataset[i]
		}
	}
	return nil
}

// Search filters the dataset by a free-text query against code, description
// (CN/EN), and category. Matching is case-insensitive so lowercase English
// queries match the stored English fields. An empty query returns everything.
func Search(q string) []HsCode {
	if q == "" {
		return Dataset
	}
	lq := toLower(q)
	out := []HsCode{}
	for _, h := range Dataset {
		if toLower(h.Code) == lq ||
			containsCI(h.Description, lq) ||
			containsCI(h.DescriptionEn, lq) ||
			containsCI(h.Category, lq) ||
			containsCI(h.CategoryEn, lq) {
			out = append(out, h)
		}
	}
	return out
}

// toLower returns a lowercase copy of s (ASCII only, sufficient for codes/EN).
func toLower(s string) string {
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch >= 'A' && ch <= 'Z' {
			ch += 32
		}
		out[i] = ch
	}
	return string(out)
}

// containsCI reports whether lowercased haystack contains the (already
// lowercased) needle.
func containsCI(haystack, needleLower string) bool {
	h := toLower(haystack)
	for i := 0; i+len(needleLower) <= len(h); i++ {
		if h[i:i+len(needleLower)] == needleLower {
			return true
		}
	}
	return false
}
