package storage

import "testing"

func TestNamePublish(t *testing.T) {
	storage := newStorageNode(t)

	cid, _ := uploadHelper(t, storage)

	nameKey, err := storage.NamePublish("hello", cid, 0)
	if err != nil {
		t.Fatal(err)
	}

	isKey, err := storage.NameIsKey(nameKey)
	if err != nil {
		t.Fatal(err)
	}
	if !isKey {
		t.Fatalf("expected %q to be a name key", nameKey)
	}
}

func TestNameIsKeyWithDatasetCid(t *testing.T) {
	storage := newStorageNode(t)

	cid, _ := uploadHelper(t, storage)

	isKey, err := storage.NameIsKey(cid)
	if err != nil {
		t.Fatal(err)
	}
	if isKey {
		t.Fatal("expected a dataset cid to not be a name key")
	}
}

func TestNameStopPublishing(t *testing.T) {
	storage := newStorageNode(t)

	cid, _ := uploadHelper(t, storage)

	if _, err := storage.NamePublish("hello", cid, 0); err != nil {
		t.Fatal(err)
	}

	if err := storage.NameStopPublishing("hello"); err != nil {
		t.Fatal(err)
	}
}

func TestNameResolve(t *testing.T) {
	node1, node2 := twoNodesHelper(t)

	cid, _ := uploadHelper(t, node1)

	nameKey, err := node1.NamePublish("hello", cid, 0)
	if err != nil {
		t.Fatal(err)
	}

	resolved, err := node2.NameResolve(nameKey)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != cid {
		t.Fatalf("expected cid %q, got %q", cid, resolved)
	}
}

func TestNameResolveKey(t *testing.T) {
	node1, node2 := twoNodesHelper(t)

	cid, _ := uploadHelper(t, node1)

	if _, err := node1.NamePublish("hello", cid, 0); err != nil {
		t.Fatal(err)
	}

	peerId, err := node1.PeerId()
	if err != nil {
		t.Fatal(err)
	}

	resolved, err := node2.NameResolveKey(peerId, "hello")
	if err != nil {
		t.Fatal(err)
	}
	if resolved != cid {
		t.Fatalf("expected cid %q, got %q", cid, resolved)
	}
}

func TestNameRefresh(t *testing.T) {
	node1, node2 := twoNodesHelper(t)

	cid, _ := uploadHelper(t, node1)

	nameKey, err := node1.NamePublish("hello", cid, 0)
	if err != nil {
		t.Fatal(err)
	}

	if err := node2.NameRefresh(nameKey); err != nil {
		t.Fatal(err)
	}
}
