package storage

import (
	"app/log"
	"app/utils"
	"errors"
)

// The Manager type in Go contains a slice of ShortURLs.
// @property {[]ShortURL} URLS - The `Manager` struct has a property `URLS` which is a slice of
// `ShortURL` structs.
type Manager struct {
	URLS []*ShortURL
}

// The `FindByShortCode` method in the `Manager` struct is used to find a `ShortURL` object by its
// `ShortCode`. It iterates over the `URLS` slice in the `Manager` struct and checks if the `ShortCode`
// of each `ShortURL` object matches the provided `SC` (ShortCode) parameter. If a match is found, it
// returns the `OriginalUrl` of that `ShortURL` object along with a `nil` error. If no match is found,
// it returns an empty string and an error indicating that the link was not found.
func (m *Manager) FindByShortCode(SC string) (*ShortURL, error) {
	for _, u := range m.URLS {
		if u.ShortCode == SC {
			return u, nil
		}
	}
	return &ShortURL{}, errors.New("ссылка не найдена")
}

// The `IncreaseClicks` method in the `Manager` struct is used to increment the click count of a
// `ShortURL` object based on its `ShortCode`. It iterates over the `URLS` slice in the `Manager`
// struct and checks if the `ShortCode` of each `ShortURL` object matches the provided `SC` (ShortCode)
// parameter. If a match is found, it calls the `increment` method on that `ShortURL` object to
// increase the click count and then returns `nil` indicating success. If no match is found, it returns
// an error indicating that the link was not found.
func (m *Manager) IncreaseClicks(SC string) error {
	for _, u := range m.URLS {
		if u.ShortCode == SC {
			u.increment()
			return nil
		}
	}
	return errors.New("ссылка не найдена")
}

// The `CheckingUniqueness` method in the `Manager` struct is used to check if a given `ShortCode` is
// already present in the list of `ShortURL` objects stored in the `Manager`.
func (m *Manager) CheckingUniquenessSC(SC string) (bool, error) {
	for _, u := range m.URLS {
		if u.ShortCode == SC {
			return false, errors.New("код уже занят")
		}
	}
	return true, nil
}

// The `CheckingUniquenessURL` method in the `Manager` struct is used to check if a given URL is
// already present in the list of `ShortURL` objects stored in the `Manager`.
func (m *Manager) CheckingUniquenessURL(url string) (bool, string) {
	for _, u := range m.URLS {
		if u.OriginalUrl == url {
			return true, u.ShortCode
		}
	}
	return false, ""
}

// The `AddURL` method in the `Manager` struct is used to add a new URL to the list of `ShortURL`
// objects stored in the `Manager`. Here's a breakdown of what the method does:
func (m *Manager) AddURL(url string) (string, error) {
	if b, sc := m.CheckingUniquenessURL(url); b {
		return sc, nil
	}
	SU, errorCSU := CreateShortURL(url)
	if errorCSU != nil {
		return "", errorCSU
	}
	for {
		success, errorCheckUniq := m.CheckingUniquenessSC(SU.ShortCode)
		if success {
			break
		} else {
			log.Error(errorCheckUniq.Error())
			SU.ShortCode, _ = utils.CreateShortCode(8)
		}
	}
	m.URLS = append(m.URLS, &SU)
	return SU.ShortCode, nil
}
