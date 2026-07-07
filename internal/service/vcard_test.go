package service

import (
	"strings"
	"testing"
)

func TestParseVCard_Success(t *testing.T) {
	rawVCard := `BEGIN:VCARD
VERSION:3.0
N:Иванов;Иван;;;
FN:Иван Иванов
ORG:Рагу и Копытце
TEL;TYPE=CELL:+79211234567
EMAIL;TYPE=WORK:ivan@ecorp.com
END:VCARD`

	parser := NewVCardService()

	contact, err := parser.ParseVCard(strings.NewReader(rawVCard))

	if err != nil {
		t.Fatalf("Ожидался успех, но получена ошибка: %v", err)
	}

	if contact.FirstName != "Иван" {
		t.Errorf("Ожидалось имя 'Иван', получено: '%s'", contact.FirstName)
	}

	if contact.LastName != "Иванов" {
		t.Errorf("Ожидалась фамилия 'Иванов', получено: '%s'", contact.LastName)
	}

	if contact.Email != "ivan@ecorp.com" {
		t.Errorf("Ожидался email 'ivan@ecorp.com', получено: '%s'", contact.Email)
	}

	if contact.Company != "Рагу и Копытце" {
		t.Errorf("Ожидалась компания 'Рагу и Копытце', получено: '%s'", contact.Company)
	}

	if contact.VCardData != rawVCard {
		t.Error("Сырые данные не сохранились в модели")
	}
}

func TestParseVCard_EmptyName(t *testing.T) {
	invalidVCard := `BEGIN:VCARD
VERSION:3.0
TEL;TYPE=CELL:+79211234567
END:VCARD`

	parser := NewVCardService()
	_, err := parser.ParseVCard(strings.NewReader(invalidVCard))

	if err == nil {
		t.Fatal("Ожидалась ошибка из-за отсуствия имени контакта, но метод завершился успешно")
	}
}
