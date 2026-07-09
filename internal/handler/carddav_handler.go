package handler

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time-manager/internal/repository"
	"time-manager/internal/service"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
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
	Collection  *struct{} `xml:"D:collection,omitempty"`
	Addressbook *struct{} `xml:"C:addressbook,omitempty"`
}

type AddressbookMultigetXML struct {
	XMLName xml.Name `xml:"urn:ietf:params:xml:ns:carddav addressbook-multiget"`
	Href    []string `xml:"DAV: href"`
}

type MultigetResponseXML struct {
	XMLName  xml.Name             `xml:"D:multistatus"`
	XMLNSD   string               `xml:"xmlns:D,attr"`
	XMLNSC   string               `xml:"xmlns:C,attr"`
	Response []ContactXMLResponse `xml:"D:response"`
}

type ContactXMLResponse struct {
	Href     string          `xml:"D:href"`
	Propstat PropstatDataXML `xml:"D:propstat"`
}

type PropstatDataXML struct {
	Status string         `xml:"D:status"`
	Prop   ContactPropXML `xml:"D:prop"`
}

type ContactPropXML struct {
	ETag        string `xml:"D:getetag"`
	AddressData string `xml:"C:address-data"`
}

func (h *CardDAVHandler) ServeAddressBookProp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusMultiStatus)

	bookIDStr := chi.URLParam(r, "id")
	bookID, err := strconv.Atoi(bookIDStr)
	if err != nil {
		http.Error(w, "invalid book id", http.StatusBadRequest)
		return
	}

	book, err := h.addressBookRepo.GetByID(r.Context(), bookID)

	var name, syncToken string
	if err != nil {
		name = "Моя адресная книга Go"
		syncToken = "initial_sync_token_123"
	} else {
		name = book.Name
		syncToken = book.SyncToken
	}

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
							Collection:  &struct{}{},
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

	contact, err := h.contactRepo.GetByUID(r.Context(), contactUID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("ETag", fmt.Sprintf(`"%s"`, contact.ETag))
	w.WriteHeader(http.StatusOK)

	w.Write([]byte(contact.VCardData))
}

func (h *CardDAVHandler) HandleAddressBookReport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusMultiStatus)

	bookIDStr := chi.URLParam(r, "id")
	bookID, _ := strconv.Atoi(bookIDStr)

	var multiget AddressbookMultigetXML
	if err := xml.NewDecoder(r.Body).Decode(&multiget); err != nil {
		http.Error(w, "invalid xml request", http.StatusBadRequest)
		return
	}

	contacts, err := h.contactRepo.GetByBookID(r.Context(), bookID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var xmlResponses []ContactXMLResponse

	for _, c := range contacts {
		hrefPath := fmt.Sprintf("/carddav/address-books/%d/%s.vcf", bookID, c.UID)

		xmlResponses = append(xmlResponses, ContactXMLResponse{
			Href: hrefPath,
			Propstat: PropstatDataXML{
				Status: "HTTP/1.1 200 OK",
				Prop: ContactPropXML{
					ETag:        fmt.Sprintf(`"%s"`, c.ETag),
					AddressData: c.VCardData,
				},
			},
		})
	}

	finalResponse := MultigetResponseXML{
		XMLNSD:   "DAV:",
		XMLNSC:   "urn:ietf:params:xml:ns:carddav",
		Response: xmlResponses,
	}

	w.Write([]byte(xml.Header))
	output, _ := xml.MarshalIndent(finalResponse, "", "  ")
	w.Write(output)
}

func (h *CardDAVHandler) HandlePutContact(w http.ResponseWriter, r *http.Request) {
	bookIDStr := chi.URLParam(r, "id")
	bookID, _ := strconv.Atoi(bookIDStr)

	contactUID := chi.URLParam(r, "uid")
	contactUID = strings.TrimSuffix(contactUID, ".vcf")

	contact, err := h.vcardSvc.ParseVCard(r.Body)
	if err != nil {
		http.Error(w, "invalid vcard data: "+err.Error(), http.StatusBadRequest)
		return
	}

	contact.UID = contactUID
	contact.AddressBookID = bookID

	contact.ETag = uuid.New().String()

	err = h.contactRepo.UpsertByUID(r.Context(), contact)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	newToken := "sync_" + uuid.New().String()
	_ = h.addressBookRepo.UpdateSyncToken(r.Context(), bookID, newToken)

	w.Header().Set("ETag", fmt.Sprintf(`"%s"`, contact.ETag))
	w.WriteHeader(http.StatusNoContent)
}

func (h *CardDAVHandler) HandleDeleteContact(w http.ResponseWriter, r *http.Request) {
	bookIDStr := chi.URLParam(r, "id")
	bookID, _ := strconv.Atoi(bookIDStr)

	contactUID := chi.URLParam(r, "uid")
	contactUID = strings.TrimSuffix(contactUID, ".vcf")

	err := h.contactRepo.DeleteByUID(r.Context(), contactUID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	newToken := "sync_del_" + uuid.New().String()
	_ = h.addressBookRepo.UpdateSyncToken(r.Context(), bookID, newToken)

	w.WriteHeader(http.StatusNoContent)
}
