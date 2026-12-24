package core

import (
	"crypto/sha256"
	"sort"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func persistedCookieKey(source string) []byte {
	sum := sha256.Sum256([]byte("go-music-dl-source-cookie|" + source + "|" + postgresCookieKey))
	return sum[:]
}

func (m *CookieManager) ReadStored() (map[string]string, error) {
	if postgresStore == nil {
		return m.GetAll(), nil
	}
	var rows []cookieEntry
	if err := postgresStore.Find(&rows).Error; err != nil {
		return nil, err
	}
	cookies := make(map[string]string, len(rows))
	for _, row := range rows {
		value, err := decryptStoredValue(persistedCookieKey(row.Source), row.Value)
		if err != nil {
			return nil, err
		}
		cookies[row.Source] = value
	}
	return cookies, nil
}

func (m *CookieManager) UpdateStored(changes map[string]string) error {
	if postgresStore == nil {
		m.SetAll(changes)
		m.Save()
		return nil
	}
	sources := make([]string, 0, len(changes))
	for source := range changes {
		sources = append(sources, source)
	}
	sort.Strings(sources)
	return postgresStore.Transaction(func(tx *gorm.DB) error {
		for _, source := range sources {
			value := strings.TrimSpace(changes[source])
			if value == "" {
				if err := tx.Delete(&cookieEntry{}, "source = ?", source).Error; err != nil {
					return err
				}
				continue
			}
			encrypted, err := encryptStoredValue(persistedCookieKey(source), value)
			if err != nil {
				return err
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "source"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
			}).Create(&cookieEntry{Source: source, Value: encrypted}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
