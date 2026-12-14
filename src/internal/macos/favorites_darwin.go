//go:build darwin

package macos

/*
#cgo CFLAGS: -Wno-deprecated-declarations
#cgo LDFLAGS: -framework CoreServices -framework CoreFoundation
#include <CoreServices/CoreServices.h>
#include <stdlib.h>
#include <string.h>

// removeURL removes all of the items in the list that resolve to url.
static void removeURL(LSSharedFileListRef list, CFURLRef url) {
	UInt32 seed;
	CFArrayRef items = LSSharedFileListCopySnapshot(list, &seed);
	if (items == NULL) {
		return;
	}

	for (CFIndex i = 0; i < CFArrayGetCount(items); i++) {
		LSSharedFileListItemRef item = (LSSharedFileListItemRef)CFArrayGetValueAtIndex(items, i);
		UInt32 flags = kLSSharedFileListNoUserInteraction | kLSSharedFileListDoNotMountVolumes;
		CFURLRef itemURL = LSSharedFileListItemCopyResolvedURL(item, flags, NULL);
		if (itemURL == NULL) {
			continue;
		}
		if (CFEqual(itemURL, url)) {
			LSSharedFileListItemRemove(list, item);
		}
		CFRelease(itemURL);
	}

	CFRelease(items);
}

// addFavorite adds the folder at path to the end of the Finder sidebar favourites.
// If the folder is already a favourite, it moves to the end.
// It returns 0 if the item was added.
static int addFavorite(const char *name, const char *path) {
	LSSharedFileListRef list = LSSharedFileListCreate(NULL, kLSSharedFileListFavoriteItems, NULL);
	if (list == NULL) {
		return 1;
	}

	CFURLRef url = CFURLCreateFromFileSystemRepresentation(NULL, (const UInt8 *)path, strlen(path), true);
	if (url == NULL) {
		CFRelease(list);
		return 2;
	}

	CFStringRef displayName = CFStringCreateWithCString(NULL, name, kCFStringEncodingUTF8);

	removeURL(list, url);
	LSSharedFileListItemRef item = LSSharedFileListInsertItemURL(list, kLSSharedFileListItemLast, displayName, NULL, url, NULL, NULL);

	int result = 3;
	if (item != NULL) {
		CFRelease(item);
		result = 0;
	}

	CFRelease(displayName);
	CFRelease(url);
	CFRelease(list);
	return result;
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// AddFavorite adds the folder at path to the end of the Finder sidebar favourites.
// If the folder is already a favourite, it moves to the end.
func AddFavorite(name string, path string) error {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	switch C.addFavorite(cName, cPath) {
	case 0:
		return nil
	case 1:
		return fmt.Errorf("cannot open the Finder favourites")
	case 2:
		return fmt.Errorf("%s is not a valid path", path)
	default:
		return fmt.Errorf("cannot add %s to the Finder favourites", path)
	}
}
