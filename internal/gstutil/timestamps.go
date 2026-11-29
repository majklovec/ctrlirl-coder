package gstutil

/*
#cgo pkg-config: gstreamer-1.0
#include <gst/gst.h>

static GstPadProbeReturn shift_timestamps(GstPad *pad, GstPadProbeInfo *info, gpointer data) {
	GstClockTime offset = GST_MSECOND * GPOINTER_TO_UINT(data);
	GstBuffer *buffer = gst_buffer_make_writable(GST_PAD_PROBE_INFO_BUFFER(info));
	if (GST_BUFFER_PTS_IS_VALID(buffer))
		GST_BUFFER_PTS(buffer) += offset;
	if (GST_BUFFER_DTS_IS_VALID(buffer))
		GST_BUFFER_DTS(buffer) += offset;
	GST_PAD_PROBE_INFO_DATA(info) = buffer;
	return GST_PAD_PROBE_OK;
}

static gboolean install_timestamp_offset(void *element, guint ms) {
	GstPad *pad = gst_element_get_static_pad(GST_ELEMENT(element), "src");
	if (pad == NULL)
		return FALSE;
	gulong probe = gst_pad_add_probe(pad, GST_PAD_PROBE_TYPE_BUFFER,
		shift_timestamps, GUINT_TO_POINTER(ms), NULL);
	gst_object_unref(pad);
	return probe != 0;
}
*/
import "C"

import (
	"fmt"

	"github.com/go-gst/go-gst/pkg/gst"
)

// OffsetTimestamps shifts outgoing PTS/DTS, not just clock scheduling.
func OffsetTimestamps(el gst.Element, ms uint) error {
	if C.install_timestamp_offset(Ptr(el), C.guint(ms)) == 0 {
		return fmt.Errorf("cannot install A/V delay on %s", el.GetName())
	}
	return nil
}
