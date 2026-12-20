package models

// SchoolProfile menyimpan identitas sekolah. Karena satu instalasi hanya untuk
// satu sekolah, tabel ini hanya berisi satu baris data.
type SchoolProfile struct {
	Base
	Name           string `gorm:"size:150;not null" json:"name"`
	NPSN           string `gorm:"size:20" json:"npsn"`
	Address        string `gorm:"type:text" json:"address"`
	Phone          string `gorm:"size:30" json:"phone"`
	Email          string `gorm:"size:150" json:"email"`
	Website        string `gorm:"size:255" json:"website"`
	HeadmasterName string `gorm:"size:150" json:"headmaster_name"`
	HeadmasterNIP  string `gorm:"size:50" json:"headmaster_nip"`
	Accreditation  string `gorm:"size:50" json:"accreditation"`
	LogoURL        string `gorm:"size:500" json:"logo_url"`
}

func (SchoolProfile) TableName() string {
	return "school_profiles"
}
