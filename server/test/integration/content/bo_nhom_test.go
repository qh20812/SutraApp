//go:build integration

package content_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/test/testutil"
)

func newContentDB(t *testing.T) (*database.DB, context.Context, context.CancelFunc) {
	t.Helper()
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	return db, ctx, cancel
}

func indexNames(t *testing.T, ctx context.Context, db *database.DB, coll string) []string {
	t.Helper()
	cur, err := db.Collection(coll).Indexes().List(ctx)
	if err != nil {
		t.Fatalf("list indexes %s lỗi: %v", coll, err)
	}
	defer cur.Close(ctx)
	var names []string
	for cur.Next(ctx) {
		var idx bson.M
		if err := cur.Decode(&idx); err != nil {
			t.Fatalf("decode index lỗi: %v", err)
		}
		if n, ok := idx["name"].(string); ok {
			names = append(names, n)
		}
	}
	return names
}

func hasString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestBoServiceCRUDIndexesAndDefaults(t *testing.T) {
	db, ctx, cancel := newContentDB(t)
	defer cancel()

	svc := content.NewBoService(db)
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes bo lỗi: %v", err)
	}
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes bo lần 2 phải idempotent: %v", err)
	}
	names := indexNames(t, ctx, db, "bo")
	for _, want := range []string{"slug_1", "hePhai_1_thuTu_1"} {
		if !hasString(names, want) {
			t.Errorf("thiếu index bo %q; có %v", want, names)
		}
	}

	daiThua, err := svc.Create(ctx, content.BoInput{Ten: "Kinh Đại Thừa", HePhai: content.HePhaiDaiThua, ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo Bộ Đại thừa lỗi: %v", err)
	}
	if daiThua.Slug != "kinh-dai-thua" || daiThua.MauTrinhBay != content.MauDaiThua || daiThua.DaXoa {
		t.Fatalf("Bộ Đại thừa mặc định sai: %+v", daiThua)
	}

	// Trùng tên + bỏ trống slug → tự thêm hậu tố -2.
	dupAuto, err := svc.Create(ctx, content.BoInput{Ten: "Kinh Đại Thừa", HePhai: content.HePhaiDaiThua, ThuTu: 2})
	if err != nil {
		t.Fatalf("tạo Bộ auto slug lỗi: %v", err)
	}
	if dupAuto.Slug != "kinh-dai-thua-2" {
		t.Errorf("auto slug trùng = %q, muốn kinh-dai-thua-2", dupAuto.Slug)
	}

	// Admin chủ động nhập slug trùng → ErrSlugTaken.
	if _, err := svc.Create(ctx, content.BoInput{Ten: "Khác", Slug: "kinh-dai-thua", HePhai: content.HePhaiDaiThua}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("slug chủ động trùng err = %v, muốn ErrSlugTaken", err)
	}

	namTong, err := svc.Create(ctx, content.BoInput{Ten: "Trung Bộ Kinh", HePhai: content.HePhaiNamTong, ThuTu: 2})
	if err != nil {
		t.Fatalf("tạo Bộ Nam tông lỗi: %v", err)
	}
	if namTong.MauTrinhBay != content.MauNamTongKinhRoi {
		t.Errorf("Bộ Nam tông mặc định mẫu = %q, muốn NamTongKinhRoi", namTong.MauTrinhBay)
	}
	tieuBo, err := svc.Create(ctx, content.BoInput{Ten: "Tiểu Bộ Kinh", HePhai: content.HePhaiNamTong, ThuTu: 3})
	if err != nil {
		t.Fatalf("tạo Tiểu Bộ lỗi: %v", err)
	}
	if tieuBo.MauTrinhBay != content.MauNamTongTieuBo {
		t.Errorf("Tiểu Bộ Kinh phải dùng mẫu NamTongTieuBo, được %q", tieuBo.MauTrinhBay)
	}

	// Validation.
	for _, in := range []content.BoInput{
		{Ten: "", HePhai: content.HePhaiDaiThua},
		{Ten: "Sai hệ phái", HePhai: "Khac"},
		{Ten: "Sai mẫu", HePhai: content.HePhaiDaiThua, MauTrinhBay: content.MauNamTongKinhRoi},
		{Ten: "Slug sai", HePhai: content.HePhaiDaiThua, Slug: "Kinh_Đại_Thừa"},
	} {
		_, err := svc.Create(ctx, in)
		var ve *content.ValidationError
		if !errors.As(err, &ve) {
			t.Errorf("input %+v err = %v, muốn ValidationError", in, err)
		}
	}

	// List theo thuTu; Get.
	list, err := svc.List(ctx)
	if err != nil || len(list) != 4 {
		t.Fatalf("List = %d, err=%v; muốn 4", len(list), err)
	}
	got, err := svc.Get(ctx, namTong.ID)
	if err != nil || got.Ten != "Trung Bộ Kinh" {
		t.Fatalf("Get Bộ lỗi: %+v err=%v", got, err)
	}
	if _, err := svc.Get(ctx, bson.NewObjectID()); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Get id lạ err = %v, muốn ErrNotFound", err)
	}

	// Update giữ slug; đổi sang slug trùng → ErrSlugTaken.
	updated, err := svc.Update(ctx, namTong.ID, content.BoInput{Ten: "Trung Bộ Kinh (sửa)", HePhai: content.HePhaiNamTong, Slug: namTong.Slug, ThuTu: 5})
	if err != nil || updated.Ten != "Trung Bộ Kinh (sửa)" || updated.ThuTu != 5 {
		t.Fatalf("Update Bộ lỗi: %+v err=%v", updated, err)
	}
	if _, err := svc.Update(ctx, namTong.ID, content.BoInput{Ten: "X", HePhai: content.HePhaiNamTong, Slug: "kinh-dai-thua"}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("Update trùng slug err = %v, muốn ErrSlugTaken", err)
	}
	if _, err := svc.Update(ctx, bson.NewObjectID(), content.BoInput{Ten: "X", HePhai: content.HePhaiDaiThua}); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Update id lạ err = %v, muốn ErrNotFound", err)
	}

	// Delete Bộ còn Kinh tham chiếu bị từ chối IN_USE.
	if _, err := db.Collection("kinh").InsertOne(ctx, bson.M{
		"slug": "kinh-test", "ten": "Kinh test", "boId": daiThua.ID, "trangThai": "Nhap",
		"phienBan": 1, "daXoa": false, "createdAt": time.Now().UTC(), "updatedAt": time.Now().UTC(),
	}); err != nil {
		t.Fatalf("seed kinh lỗi: %v", err)
	}
	if err := svc.Delete(ctx, daiThua.ID); !errors.Is(err, content.ErrInUse) {
		t.Errorf("xoá Bộ còn Kinh err = %v, muốn ErrInUse", err)
	}

	// Xoá mềm Bộ không còn tham chiếu.
	if err := svc.Delete(ctx, tieuBo.ID); err != nil {
		t.Fatalf("xoá Bộ rỗng lỗi: %v", err)
	}
	if _, err := svc.Get(ctx, tieuBo.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Bộ đã xoá mềm vẫn Get được: %v", err)
	}
	if err := svc.Delete(ctx, tieuBo.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("xoá lại Bộ đã xoá err = %v, muốn ErrNotFound", err)
	}
}

func TestNhomKinhTreeOrderingPathsCyclesAndCrossBo(t *testing.T) {
	db, ctx, cancel := newContentDB(t)
	defer cancel()

	boSvc := content.NewBoService(db)
	if err := boSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes bo lỗi: %v", err)
	}
	svc := content.NewNhomKinhService(db)
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes nhom_kinh lỗi: %v", err)
	}
	if err := svc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes nhom_kinh lần 2 lỗi: %v", err)
	}
	names := indexNames(t, ctx, db, "nhom_kinh")
	for _, want := range []string{"boId_1_chaId_1_thuTu_1", "boId_1_slug_1", "toTienIds_1"} {
		if !hasString(names, want) {
			t.Errorf("thiếu index nhom_kinh %q; có %v", want, names)
		}
	}

	bo, err := boSvc.Create(ctx, content.BoInput{Ten: "Trung Bộ Kinh", HePhai: content.HePhaiNamTong})
	if err != nil {
		t.Fatalf("tạo Bộ lỗi: %v", err)
	}
	bo2, err := boSvc.Create(ctx, content.BoInput{Ten: "Trường Bộ Kinh", HePhai: content.HePhaiNamTong})
	if err != nil {
		t.Fatalf("tạo Bộ 2 lỗi: %v", err)
	}
	boDaiThua, err := boSvc.Create(ctx, content.BoInput{Ten: "Kinh Đại Thừa", HePhai: content.HePhaiDaiThua})
	if err != nil {
		t.Fatalf("tạo Bộ Đại thừa lỗi: %v", err)
	}

	// Nhóm kinh chỉ dành cho Bộ Nam tông — Kinh rời.
	if _, err := svc.Create(ctx, content.NhomKinhInput{BoID: boDaiThua.ID, Ten: "Sai"}); err == nil {
		t.Fatal("tạo Nhóm kinh trong Bộ Đại thừa phải lỗi")
	}

	rootA, err := svc.Create(ctx, content.NhomKinhInput{BoID: bo.ID, Ten: "Phần Căn Bản", ThuTu: 2})
	if err != nil {
		t.Fatalf("tạo rootA lỗi: %v", err)
	}
	rootB, err := svc.Create(ctx, content.NhomKinhInput{BoID: bo.ID, Ten: "Thiên Có Kệ", ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo rootB lỗi: %v", err)
	}
	childA1, err := svc.Create(ctx, content.NhomKinhInput{BoID: bo.ID, ChaID: &rootA.ID, Ten: "Phẩm Pháp Môn Căn Bản", ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo childA1 lỗi: %v", err)
	}
	grand, err := svc.Create(ctx, content.NhomKinhInput{BoID: bo.ID, ChaID: &childA1.ID, Ten: "Chương Một Pháp", ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo grand lỗi: %v", err)
	}
	if len(rootA.ToTienIDs) != 0 || len(childA1.ToTienIDs) != 1 || childA1.ToTienIDs[0] != rootA.ID {
		t.Errorf("toTienIds childA1 = %v", childA1.ToTienIDs)
	}
	if len(grand.ToTienIDs) != 2 || grand.ToTienIDs[0] != rootA.ID || grand.ToTienIDs[1] != childA1.ID {
		t.Errorf("toTienIds grand = %v", grand.ToTienIDs)
	}

	// Slug duy nhất trong cùng Bộ; cùng slug ở Bộ khác được phép.
	if _, err := svc.Create(ctx, content.NhomKinhInput{BoID: bo.ID, Ten: "Phần Căn Bản", Slug: rootA.Slug}); !errors.Is(err, content.ErrSlugTaken) {
		t.Errorf("trùng slug cùng Bộ err = %v, muốn ErrSlugTaken", err)
	}
	if _, err := svc.Create(ctx, content.NhomKinhInput{BoID: bo2.ID, Ten: "Phần Căn Bản"}); err != nil {
		t.Errorf("trùng slug khác Bộ phải được phép: %v", err)
	}
	sameBoAuto, err := svc.Create(ctx, content.NhomKinhInput{BoID: bo.ID, Ten: "Thiên Có Kệ", ThuTu: 99})
	if err != nil {
		t.Errorf("auto slug trùng trong Bộ phải thêm hậu tố: %v", err)
	} else if sameBoAuto.Slug != "thien-co-ke-2" {
		t.Errorf("auto slug trùng = %q, muốn thien-co-ke-2", sameBoAuto.Slug)
	}

	// Cross-Bộ: cha thuộc Bộ khác bị từ chối.
	otherRoot, _ := svc.Create(ctx, content.NhomKinhInput{BoID: bo2.ID, Ten: "Nhóm Bộ 2"})
	if _, err := svc.Create(ctx, content.NhomKinhInput{BoID: bo.ID, ChaID: &otherRoot.ID, Ten: "Con lai"}); err == nil {
		t.Error("cha khác Bộ phải bị từ chối")
	}

	// Tree sắp thứ tự root theo thuTu, con lồng đúng.
	tree, err := svc.Tree(ctx, bo.ID)
	if err != nil {
		t.Fatalf("Tree lỗi: %v", err)
	}
	if len(tree) < 3 || tree[0].ID != rootB.ID || tree[1].ID != rootA.ID {
		t.Fatalf("Tree root order sai: %+v", tree)
	}
	if len(tree[1].Children) != 1 || tree[1].Children[0].ID != childA1.ID || len(tree[1].Children[0].Children) != 1 || tree[1].Children[0].Children[0].ID != grand.ID {
		t.Fatalf("Tree con lồng sai: %+v", tree[1])
	}

	// Breadcrumb path root → node.
	path, err := svc.Breadcrumb(ctx, grand.ID)
	if err != nil {
		t.Fatalf("Breadcrumb lỗi: %v", err)
	}
	if len(path) != 3 || path[0].ID != rootA.ID || path[1].ID != childA1.ID || path[2].ID != grand.ID {
		t.Fatalf("Breadcrumb sai: %+v", path)
	}

	// Chống chu trình: không thể là cha của chính mình hoặc con cháu.
	if _, err := svc.Update(ctx, rootA.ID, content.NhomKinhInput{BoID: bo.ID, ChaID: &rootA.ID, Ten: rootA.Ten}); err == nil {
		t.Error("tự làm cha phải lỗi")
	}
	if _, err := svc.Update(ctx, rootA.ID, content.NhomKinhInput{BoID: bo.ID, ChaID: &grand.ID, Ten: rootA.Ten}); err == nil {
		t.Error("đặt cha là con cháu phải lỗi chu trình")
	}

	// Đổi cha childA1 sang rootB → cập nhật toTienIds cho cả cây con.
	moved, err := svc.Update(ctx, childA1.ID, content.NhomKinhInput{BoID: bo.ID, ChaID: &rootB.ID, Ten: childA1.Ten, Slug: childA1.Slug, ThuTu: 2})
	if err != nil {
		t.Fatalf("Update đổi cha lỗi: %v", err)
	}
	if len(moved.ToTienIDs) != 1 || moved.ToTienIDs[0] != rootB.ID {
		t.Errorf("toTienIds sau khi đổi cha = %v", moved.ToTienIDs)
	}
	updatedGrand, _ := svc.Get(ctx, grand.ID)
	if len(updatedGrand.ToTienIDs) != 2 || updatedGrand.ToTienIDs[0] != rootB.ID || updatedGrand.ToTienIDs[1] != childA1.ID {
		t.Errorf("toTienIds con cháu sau khi đổi cha = %v", updatedGrand.ToTienIDs)
	}

	// Xoá khi còn nhóm con/Kinh bị từ chối; xoá lá thành công.
	if err := svc.Delete(ctx, childA1.ID); !errors.Is(err, content.ErrInUse) {
		t.Errorf("xoá nhóm còn con err = %v, muốn ErrInUse", err)
	}
	if _, err := db.Collection("kinh").InsertOne(ctx, bson.M{
		"slug": "kinh-nhom", "ten": "Kinh trong nhóm", "boId": bo.ID, "nhomKinhId": grand.ID,
		"trangThai": "Nhap", "phienBan": 1, "daXoa": false, "createdAt": time.Now().UTC(), "updatedAt": time.Now().UTC(),
	}); err != nil {
		t.Fatalf("seed kinh lỗi: %v", err)
	}
	if err := svc.Delete(ctx, grand.ID); !errors.Is(err, content.ErrInUse) {
		t.Errorf("xoá nhóm còn Kinh err = %v, muốn ErrInUse", err)
	}
	if err := svc.Delete(ctx, sameBoAuto.ID); err != nil {
		t.Fatalf("xoá nhóm lá lỗi: %v", err)
	}
	if _, err := svc.Get(ctx, sameBoAuto.ID); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("nhóm đã xoá vẫn Get được: %v", err)
	}
}
