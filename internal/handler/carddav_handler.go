package handler

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time-manager/internal/repository"
	"time-manager/internal/service"

	"github.com/go-chi/chi"
)

type CardDAVHandler struct {
	userRepo        repository.UserRepositoryInterface
	addressBookRepo repository.AddressBookRepositoryInterface
	contactRepo     repository.ContactRepositoryInterface
	vcardSvc        *service.VCardService
}

func NewCardDAVHandler(ur repository.UserRepositoryInterface, abr repository.AddressBookRepositoryInterface, cr repository.ContactRepositoryInterface, vs *service.VCardService) *CardDAVHandler {
	return &CardDAVHandler{
		userRepo:        ur,
		addressBookRepo: abr,
		contactRepo:     cr,
		vcardSvc:        vs,
	}
}

type MultistatusXML struct {
	XMLName  xml.Name      `xml:"D:multistatus"`
	XMLNSD   string        `xml:"xmlns:D,attr"`
	XMLNSC   string        `xml:"xmlns:C,attr"`
	Response []ResponseXML `xml:"D:response"`
}

type ResponseXML struct {
	Href     string      `xml:"D:href"`
	Propstat PropstatXML `xml:"D:propstat"`
}

type PropstatXML struct {
	Prop   PropXML `xml:"D:prop"`
	Status string  `xml:"D:status"`
}

type PropXML struct {
	Displayname  string           `xml:"D:displayname,omitempty"`
	Resourcetype *ResourceTypeXML `xml:"D:resourcetype,omitempty"`
	SyncToken    string           `xml:"D:sync-token,omitempty"`
}
type ResourceTypeXML struct {
	Colection   *struct{} `xml:"D:collection,omitempty"`
	Addressbook *struct{} `xml:"C:addressbook,omitempty"`
}

func (h *CardDAVHandler) ServeAddressBookProp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusMultiStatus)

	// bookIDStr := chi.URLParam(r, "id")
	// bookID, _ := strconv.Atoi(bookIDStr)

	// ctx := r.Context()

	// query := `SELECT id, name, sync_token FROM address_books WHERE id = $1`

	var name, syncToken string

	name = "Мои контакты CardDAV"
	syncToken = "http://sabredav.org"

	resp := MultistatusXML{
		XMLNSD: "DAV:",
		XMLNSC: "urn:ietf:params:xml:ns:carddav",
		Response: []ResponseXML{
			{
				Href: r.URL.Path,
				Propstat: PropstatXML{
					Status: "HTTP/1.1 200 OK",
					Prop: PropXML{
						Displayname: name,
						Resourcetype: &ResourceTypeXML{
							Colection:   &struct{}{},
							Addressbook: &struct{}{},
						},
						SyncToken: syncToken,
					},
				},
			},
		},
	}

	output, err := xml.MarshalIndent(resp, "", "  ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(xml.Header))
	w.Write(output)
}

func (h *CardDAVHandler) ServeContactVCard(w http.ResponseWriter, r *http.Request) {
	contactUID := chi.URLParam(r, "uid")
	contactUID = strings.TrimSuffix(contactUID, ".vcf")

	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("ETag", fmt.Sprintf(`"%s"`, contactUID))
	w.WriteHeader(http.StatusOK)

	vcardFake := fmt.Sprintf("BEGIN:VCARD\nVERSION:3.0\nFN:Тест CardDAV\nTEL:+79998887766\nUID:%s\nEND:VCARD", contactUID)
	w.Write([]byte(vcardFake))
}
