package ddevice

import (
	"testing"
)

func TestFingerprintFrom_DefaultAndOrder(t *testing.T) {
	info := &Info{
		OsVersion:    "Windows 11 专业版",
		Arch:         "AMD64",
		Hostname:     "DREAMGOD",
		GpuModel:     "NVIDIA GeForce RTX 4060 Ti",
		BoardVendor:  "ASUSTeK COMPUTER INC.",
		BoardProduct: "TUF GAMING B760M-PLUS WIFI",
		CpuModel:     "Intel(R) Core(TM) i7-14700KF",
		DiskId:       "03028030042525203101",
		DiskModel:    "SanDisk Extreme Pro",
	}

	def := FingerprintFrom(info)
	explicit := FingerprintFrom(info, PartOsVersion, PartBoardProduct, PartCpuModel, PartDiskId)
	if def == "" || def != explicit {
		t.Fatalf("default fingerprint mismatch: def=%s explicit=%s", def, explicit)
	}

	// 传入顺序打乱应相同
	shuffled := FingerprintFrom(info, PartDiskId, PartCpuModel, PartOsVersion, PartBoardProduct)
	if shuffled != def {
		t.Fatalf("order should not matter: got %s want %s", shuffled, def)
	}

	// 多一个 Gpu 应不同
	withGPU := FingerprintFrom(info, PartOsVersion, PartBoardProduct, PartCpuModel, PartDiskId, PartGpuModel)
	if withGPU == "" || withGPU == def {
		t.Fatalf("adding Gpu should change fingerprint")
	}
}

func TestIDFrom(t *testing.T) {
	info := &Info{DiskId: "ABC123"}
	id := IDFrom(info)
	if id == "" || len(id) != 32 {
		t.Fatalf("unexpected id: %q", id)
	}
	if IDFrom(&Info{}) != "" {
		t.Fatal("empty DiskId should yield empty ID")
	}
	if IDFrom(nil) != "" {
		t.Fatal("nil info should yield empty ID")
	}
}

func TestCleanAndNormalize(t *testing.T) {
	if cleanValue("To Be Filled By O.E.M.") != "" {
		t.Fatal("OEM placeholder should be empty")
	}
	if cleanValue("0000_0000_0000_0002.") != "" {
		t.Fatal("zero serial should be empty")
	}
	got := normalizeOsVersion("Microsoft Windows 11 专业版 (Build 26200)")
	if got != "Windows 11 专业版" {
		t.Fatalf("OsVersion normalize got %q", got)
	}
}

func TestCollectSmoke(t *testing.T) {
	r := Collect()
	if !r.IsOK() {
		t.Fatalf("Collect failed: %s", r.Msg)
	}
	if r.Data == nil {
		t.Fatal("nil data")
	}
	if r.Data.Hostname == "" && r.Data.Arch == "" {
		t.Fatal("expected at least Hostname or Arch")
	}
	// Fingerprint / ID 不应 panic
	_ = Fingerprint()
	_ = ID()
	_ = OsVersion()
	_ = GpuModel()
	_ = DiskId()
}
