package project

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"slices"
	"testing"
)

func TestEntityImageAssetsFollowReferences(t *testing.T) {
	document, err := Create("World", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	var original bytes.Buffer
	if err := png.Encode(&original, image.NewNRGBA(image.Rect(0, 100, 800, 700))); err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(original.Bytes())
	prepared, err := PrepareEntityImage(encoded)
	if err != nil {
		t.Fatal(err)
	}
	preview := prepared.PreviewDataURL()
	var crop bytes.Buffer
	if err := png.Encode(&crop, image.NewNRGBA(image.Rect(0, 0, 80, 80))); err != nil {
		t.Fatal(err)
	}
	cropEncoded := base64.StdEncoding.EncodeToString(crop.Bytes())
	cropped, err := prepared.WithPrimaryPreview(cropEncoded)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prepared.WithPrimaryPreview(encoded); err == nil {
		t.Fatal("accepted a non-square crop")
	}
	path, revision := document.Project.Path, document.Revision
	collections := []Collection{{ID: "volume", Title: "Volume", Kind: CollectionKindCompilation, ImageID: "bookart"}}
	rootOrder := []RootItem{{ID: "volume", Collection: true}}
	characters := []Character{{ID: "hero", Name: "Hero", ImageID: "portrait"}}
	locations := []Location{{ID: "town", Title: "Town", ImageID: "portrait"}}
	characterGroups := []CharacterGroup{{ID: "cast", Title: "Cast", ImageID: "castart"}}
	locationGroups := []LocationGroup{{ID: "region", Title: "Region", ImageID: "regionart"}}
	phenomena := []CulturalPhenomenon{{ID: "chess", Title: "Tower Chess", ImageID: "board"}}
	phenomenonGroups := []CulturalPhenomenonGroup{{ID: "games", Title: "Games", PhenomenonIDs: []string{"chess"}, ImageID: "gamesart"}}
	artifactGroups := []ArtifactGroup{{ID: "relics", Title: "Relics", ImageID: "relicart"}}
	historyGroups := []HistoryEventGroup{{ID: "timeline", Title: "Timeline", ImageID: "timelineart"}}
	save := func(uploads map[string]PreparedEntityImage) error {
		next, err := Save(path, revision, document.Texts, collections, rootOrder,
			characters, characterGroups, locations, locationGroups, nil, artifactGroups, nil, historyGroups, SaveOptions{
				EntityImages: uploads, CulturalPhenomena: &phenomena, CulturalPhenomenonGroups: &phenomenonGroups,
			})
		if err == nil {
			revision = next
		}
		return err
	}

	if err := save(map[string]PreparedEntityImage{
		"portrait": cropped, "bookart": prepared, "castart": prepared, "regionart": prepared, "relicart": prepared, "timelineart": prepared,
		"board": prepared, "gamesart": prepared,
	}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Characters[0].ImageID != "portrait" || reopened.Locations[0].ImageID != "portrait" {
		t.Fatal("image references did not survive reopening")
	}
	if reopened.CulturalPhenomena[0].ImageID != "board" || reopened.CulturalPhenomenonGroups[0].ImageID != "gamesart" {
		t.Fatal("culture image references did not survive reopening")
	}
	if got, err := EntityPrimaryImagePreview(path, "portrait"); err != nil || got != "data:image/png;base64,"+cropEncoded {
		t.Fatalf("primary crop did not survive reopening: %v", err)
	}
	if got, err := EntityPrimaryImagePreview(path, "bookart"); err != nil || got != preview {
		t.Fatalf("uncropped image lost its primary preview: %v", err)
	}
	if reopened.Collections[0].ImageID != "bookart" || reopened.CharacterGroups[0].ImageID != "castart" ||
		reopened.LocationGroups[0].ImageID != "regionart" || reopened.ArtifactGroups[0].ImageID != "relicart" ||
		reopened.HistoryEventGroups[0].ImageID != "timelineart" {
		t.Fatal("collection or group image references did not survive reopening")
	}
	savedOriginal, err := readProjectAsset(path, entityImagePath("portrait")+"original", maxImageSize)
	if err != nil || !bytes.Equal(savedOriginal, original.Bytes()) {
		t.Fatalf("original image did not survive saving: %v", err)
	}

	characters[0].ImageID = ""
	characters[0].ImageIDs = []string{"portrait", "additional"}
	if err := save(nil); err == nil {
		t.Fatal("saved a reference to a missing gallery image")
	}
	if err := save(map[string]PreparedEntityImage{"additional": cropped}); err != nil {
		t.Fatal(err)
	}
	reopened, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(reopened.Characters[0].ImageIDs, characters[0].ImageIDs) {
		t.Fatal("gallery image order did not survive reopening")
	}

	primary := "additional"
	characters[0].PrimaryImageID = &primary
	characters[0].ImageIDs = []string{"replacement"}
	if err := save(map[string]PreparedEntityImage{"replacement": prepared}); err != nil {
		t.Fatal(err)
	}
	if got, err := EntityImagePreview(path, "portrait"); err != nil || got != preview {
		t.Fatalf("replacing one entity's image affected the other reference: %v", err)
	}
	if got, err := EntityImageOriginal(path, primary); err != nil || got != "data:image/png;base64,"+encoded {
		t.Fatalf("removing the primary from the gallery affected its original: %v", err)
	}
	if got, err := EntityPrimaryImagePreview(path, primary); err != nil || got != "data:image/png;base64,"+cropEncoded {
		t.Fatalf("removing the primary from the gallery affected its crop: %v", err)
	}

	locations = nil
	if err := save(nil); err != nil {
		t.Fatal(err)
	}
	if _, err := EntityImagePreview(path, "portrait"); err == nil {
		t.Fatal("archive retained an unreferenced preview")
	}
	removedOriginal, err := readProjectAsset(path, entityImagePath("portrait")+"original", maxImageSize)
	if err != nil || removedOriginal != nil {
		t.Fatalf("archive retained an unreferenced original: %v", err)
	}
	removedCrop, err := readProjectAsset(path, entityImagePath("portrait")+entityPrimaryPreview, maxEntityImagePreview)
	if err != nil || removedCrop != nil {
		t.Fatalf("archive retained an unreferenced crop: %v", err)
	}
	duplicate, err := Duplicate(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"additional", "replacement", "bookart", "castart", "regionart", "relicart", "timelineart"} {
		if got, err := EntityImagePreview(duplicate.Path, id); err != nil || got != preview {
			t.Fatalf("duplicating the project lost image %q: %v", id, err)
		}
	}
}
