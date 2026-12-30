package feature_test

import (
	"bytes"
	"image"
	"image/jpeg"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// stored counts the files of a folder.
func stored(t *testing.T, client *laraveltest.Client, disk, folder string, want int, when string) {
	t.Helper()
	var files []string
	for file, err := range client.Disk(disk).AllFiles(client.Context(), folder) {
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	if len(files) != want {
		t.Errorf("%s: %s has %v, want %d", when, folder, files, want)
	}
}

func withDisks(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.FakeDisk("local"), laraveltest.FakeDisk("public"))
}

func TestACoverIsForWhoeverMayReadTheArticle(t *testing.T) {
	client := withDisks(t)
	author := client.Create(factories.User)
	client.Create(factories.Article.For(client.Create(factories.Category)), func(article *models.Article) { article.UserID, article.Slug = author.ID, "cancel" })
	in, target := client.ActingAs(&author), "/api/articles/cancel/cover"
	expect(t, in.Upload(target, url.Values{"alt": {"An order"}}, webtest.FakeImage("image", "a.png", 8, 8)), 201, "a cover")
	expect(t, client.Get(target), 404, "a guest and the cover of a draft")
	expect(t, in.Get(target), 200, "the author and the cover of a draft")
	stored(t, client, "public", "", 0, "the cover of a draft")

	expect(t, in.PostJSON("/api/articles/cancel/publication", nil), 200, "publishing")
	expect(t, client.Get(target), 200, "a guest and the cover of a published article")
	expect(t, in.DeleteJSON("/api/articles/cancel/publication", nil), 204, "withdrawing")
	expect(t, client.Get(target), 404, "a guest and the cover of a withdrawn article")
}

// refuse makes the database refuse a change, after the file of it was stored.
func refuse(t *testing.T, client *laraveltest.Client, change string) {
	t.Helper()
	if _, err := db.From(client.Context()).Exec(client.Context(), "create trigger refuse before "+change+" begin select raise(abort, 'no'); end"); err != nil {
		t.Fatal(err)
	}
}

func TestAnUploadThatFailsLeavesNoFile(t *testing.T) {
	image := func(field string) webtest.File { return webtest.FakeImage(field, "a.png", 8, 8) }
	for name, test := range map[string]struct {
		change, disk, folder string
		upload               func(*laraveltest.Client) *webtest.Response
	}{
		"attachments": {"insert on attachments", "local", "attachments", func(client *laraveltest.Client) *webtest.Response {
			agent := client.Create(factories.User)
			client.Create(factories.Ticket)

			return client.ActingAs(&agent).Upload("/api/tickets/1/attachments", nil, image("files"), image("files"))
		}},
		"a cover": {"insert on attachments", "local", "covers", func(client *laraveltest.Client) *webtest.Response {
			author := client.Create(factories.User)
			client.Create(factories.Article.For(client.Create(factories.Category)), func(article *models.Article) { article.UserID, article.Slug = author.ID, "cancel" })

			return client.ActingAs(&author).Upload("/api/articles/cancel/cover", url.Values{"alt": {"An order"}}, image("image"))
		}},
		"an avatar": {"update of avatar_path on users", "public", "avatars", func(client *laraveltest.Client) *webtest.Response {
			user := client.Create(factories.User)

			return client.ActingAs(&user).Upload("/api/profile/avatar", nil, image("avatar"))
		}},
		"a photograph": {"update of photo_path on devices", "local", "devices", func(client *laraveltest.Client) *webtest.Response {
			technician, device := client.Create(factories.User, with(models.RoleTechnician, false)), client.Create(factories.Device)

			return client.ActingAs(&technician).Upload("/api/v2/devices/"+device.ID.String()+"/photo", nil, image("photo"))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			client := withDisks(t)
			refuse(t, client, test.change)
			expect(t, test.upload(client), 500, "an upload that the database refuses")
			stored(t, client, test.disk, test.folder, 0, "an upload that failed")
		})
	}
}

func TestACoverIsFoundWhereItIsStored(t *testing.T) {
	client := withDisks(t)
	author := client.Create(factories.User)
	client.Create(factories.Article.For(client.Create(factories.Category)), func(article *models.Article) { article.UserID, article.Slug = author.ID, "cancel" })
	in, alt := client.ActingAs(&author), url.Values{"alt": {"An order"}}
	var cover struct{ ID string }
	expect(t, in.Upload("/api/articles/cancel/cover", alt, webtest.FakeImage("image", "a.png", 8, 8)), 201, "a cover")
	decode(t, in.Upload("/api/articles/cancel/cover", alt, webtest.FakeImage("image", "b.png", 8, 8)), &cover)
	stored(t, client, "local", "covers", 1, "a new cover")
	client.AssertDatabaseCount("attachments", 1)
	expect(t, in.GetJSON("/api/attachments/"+cover.ID), 200, "downloading the cover")

	expect(t, in.DeleteJSON("/api/attachments/"+cover.ID, nil), 204, "deleting the cover")
	stored(t, client, "local", "covers", 0, "a deleted cover")
	expect(t, in.Upload("/api/articles/cancel/cover", alt, webtest.FakeImage("image", "c.png", 8, 8)), 201, "a third cover")
	expect(t, in.DeleteJSON("/api/articles/cancel", nil), 204, "deleting the article")
	stored(t, client, "local", "covers", 0, "a deleted article")
	client.AssertDatabaseEmpty("attachments")
}

// Nobody could find the files of a deleted comment to delete them.
func TestADeletedCommentTakesItsFiles(t *testing.T) {
	client := withDisks(t)
	agent := client.Create(factories.User)
	comment := client.Create(factories.Comment.For(client.Create(factories.Ticket)).For(agent))
	if err := client.Disk("local").Put(client.Context(), "attachments/log.txt", []byte("It broke.")); err != nil {
		t.Fatal(err)
	}
	if err := model.CreateRelated(client.Context(), &comment, &models.Attachment{Name: "log.txt", Path: "attachments/log.txt", ContentType: "text/plain", Size: 9}); err != nil {
		t.Fatal(err)
	}
	expect(t, client.ActingAs(&agent).DeleteJSON("/api/comments/1", nil), 204, "deleting the comment")
	stored(t, client, "local", "attachments", 0, "a deleted comment")
	client.AssertDatabaseEmpty("attachments")
}

func TestANewAvatarReplacesTheOldFile(t *testing.T) {
	client := withDisks(t)
	user := client.Create(factories.User)
	for range 2 {
		expect(t, tokenOf(t, client, user, "account").Upload("/api/profile/avatar", nil, webtest.FakeImage("avatar", "me.png", 8, 8)), 201, "an avatar")
	}
	stored(t, client, "public", "avatars", 1, "a second avatar")
}

func TestADeletedDeviceTakesItsPhotograph(t *testing.T) {
	client := withDisks(t)
	technician, device := client.Create(factories.User, with(models.RoleTechnician, false)), client.Create(factories.Device)
	in, target := client.ActingAs(&technician), "/api/v2/devices/"+device.ID.String()
	expect(t, in.Upload(target+"/photo", nil, webtest.FakeImage("photo", "front.png", 8, 8)), 201, "a photograph")
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewGray(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	expect(t, in.Upload(target+"/photo", url.Values{"replaces": {"true"}}, webtest.File{Field: "photo", Name: "front.jpg", Content: jpg.Bytes()}), 201, "another kind of photograph")
	stored(t, client, "local", "devices", 1, "a second photograph")
	if res := in.DeleteJSON(target, nil); res.Status >= 300 {
		t.Fatalf("deleting the device: %d", res.Status)
	}
	stored(t, client, "local", "devices", 0, "a deleted device")
}
