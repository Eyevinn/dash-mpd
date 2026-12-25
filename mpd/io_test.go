package mpd_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Eyevinn/dash-mpd/mpd"
	"github.com/Eyevinn/dash-mpd/xml"
	"github.com/stretchr/testify/require"
)

func TestWriteXML(t *testing.T) {
	m := mpd.NewMPD(mpd.STATIC_TYPE)
	p := mpd.NewPeriod()
	p.Id = "p0"
	p.Start = mpd.Seconds2DurPtr(0)
	m.AppendPeriod(p)

	// WriteXML and (*MPD).Write produce identical output, since Write delegates.
	var viaWriteXML, viaMethod strings.Builder
	nXML, err := mpd.WriteXML(m, &viaWriteXML, "  ", true)
	require.NoError(t, err)
	nMethod, err := m.Write(&viaMethod, "  ", true)
	require.NoError(t, err)
	require.Equal(t, viaMethod.String(), viaWriteXML.String())
	require.Equal(t, nMethod, nXML)

	// The returned byte count matches the bytes actually written.
	require.Equal(t, viaWriteXML.Len(), nXML)
	// withHeader=true prepends the XML declaration.
	require.True(t, strings.HasPrefix(viaWriteXML.String(), "<?xml"))

	// withHeader=false omits the declaration.
	var noHeader strings.Builder
	_, err = mpd.WriteXML(m, &noHeader, "  ", false)
	require.NoError(t, err)
	require.False(t, strings.HasPrefix(noHeader.String(), "<?xml"))
	require.True(t, strings.HasPrefix(noHeader.String(), "<MPD"))
}

func TestPeriodWriteToString(t *testing.T) {
	p := mpd.NewPeriod()
	p.Id = "p0"
	p.Start = mpd.Seconds2DurPtr(0)

	out, err := p.WriteToString("  ")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(out, "<Period"))
	require.Contains(t, out, `id="p0"`)
	require.Contains(t, out, `start="PT0S"`)
	// A bare Period fragment carries no XML declaration.
	require.NotContains(t, out, "<?xml")
}

func TestPeriodWrite(t *testing.T) {
	p := mpd.NewPeriod()
	p.Id = "p0"
	p.Start = mpd.Seconds2DurPtr(0)

	var sb strings.Builder
	n, err := p.Write(&sb, "  ")
	require.NoError(t, err)
	require.Equal(t, sb.Len(), n)

	// (*Period).Write and (*Period).WriteToString agree.
	str, err := p.WriteToString("  ")
	require.NoError(t, err)
	require.Equal(t, str, sb.String())
}

func TestDateTime(t *testing.T) {
	cases := []struct {
		inTimeS  float64
		dateTime mpd.DateTime
	}{
		{0, "1970-01-01T00:00:00Z"},
		{0.5, "1970-01-01T00:00:00.5Z"},
		{0.333, "1970-01-01T00:00:00.333Z"},
		{0.666, "1970-01-01T00:00:00.666Z"},
		{-1, "1969-12-31T23:59:59Z"},
		{946684800, "2000-01-01T00:00:00Z"},
	}
	for _, tc := range cases {
		got := mpd.ConvertToDateTime(tc.inTimeS)
		require.Equal(t, tc.dateTime, got)
	}
}

func TestDateTimeS(t *testing.T) {
	cases := []struct {
		inTimeS  int64
		dateTime mpd.DateTime
	}{
		{0, "1970-01-01T00:00:00Z"},
		{-1, "1969-12-31T23:59:59Z"},
		{946684800, "2000-01-01T00:00:00Z"},
	}
	for _, tc := range cases {
		got := mpd.ConvertToDateTimeS(tc.inTimeS)
		require.Equal(t, tc.dateTime, got)
	}
}

func TestDateTimeMS(t *testing.T) {
	cases := []struct {
		inTimeMS int64
		dateTime mpd.DateTime
	}{
		{0, "1970-01-01T00:00:00Z"},
		{-500, "1969-12-31T23:59:59.5Z"},
		{946684800120, "2000-01-01T00:00:00.12Z"},
	}
	for _, tc := range cases {
		got := mpd.ConvertToDateTimeMS(tc.inTimeMS)
		require.Equal(t, tc.dateTime, got)
	}
}

func TestConvertToSeconds(t *testing.T) {
	cases := []struct {
		desc     string
		dateTime mpd.DateTime
		wanted   float64
		err      string
	}{
		{
			desc:     "epoch start",
			dateTime: mpd.DateTime("1970-01-01T00:00:00Z"),
			wanted:   0,
			err:      "",
		},
		{
			desc:     "3.84s",
			dateTime: mpd.DateTime("1970-01-01T00:00:03.84Z"),
			wanted:   3.84,
			err:      "",
		},
		{
			desc:     "bad time",
			dateTime: mpd.DateTime("1970-01-01T00:00"),
			wanted:   0,
			err:      `parsing time "1970-01-01T00:00" as "2006-01-02T15:04:05.999Z07:00": cannot parse "" as ":"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := tc.dateTime.ConvertToSeconds()
			if tc.err == "" {
				require.NoError(t, err)
				require.Equal(t, tc.wanted, got)
			} else {
				require.Error(t, err)
				require.Equal(t, tc.err, err.Error())
			}
		})
	}
}

func TestMPDFromBytesGreaterThanInCharData(t *testing.T) {
	// A '>' needs no escaping in character data. Decode in a goroutine, so that
	// a decoder that loops forever fails the test instead of hanging it.
	data := []byte(`<MPD xmlns="urn:mpeg:dash:schema:mpd:2011" type="static">` +
		`<ProgramInformation><Title>News > Sport</Title></ProgramInformation>` +
		`<BaseURL>a>b</BaseURL></MPD>`)
	type result struct {
		m   *mpd.MPD
		err error
	}
	done := make(chan result, 1)
	go func() {
		m, err := mpd.MPDFromBytes(data)
		done <- result{m, err}
	}()
	select {
	case r := <-done:
		require.NoError(t, r.err)
		require.Equal(t, "News > Sport", r.m.ProgramInformation[0].Title)
		require.Equal(t, mpd.AnyURI("a>b"), r.m.BaseURL[0].Value)
	case <-time.After(5 * time.Second):
		t.Fatal("MPDFromBytes did not return")
	}
}

func TestReadBadAttributeValue(t *testing.T) {
	cases := []struct {
		input, element, attr string
		line                 int
		msg                  string
	}{
		{
			"<MPD>\n<Period start=\"-PT4S\"/></MPD>", "Period", "start", 2,
			`Period@start="-PT4S": duration cannot be negative`,
		},
		{
			`<MPD><Period><AdaptationSet maxWidth="abc"/></Period></MPD>`, "AdaptationSet", "maxWidth", 1,
			`AdaptationSet@maxWidth="abc": strconv.ParseUint: parsing "abc": invalid syntax`,
		},
	}
	for _, tc := range cases {
		got, err := mpd.ReadFromString(tc.input)
		require.Nil(t, got)
		require.EqualError(t, err, tc.msg)
		var attrErr *xml.UnmarshalAttrError
		require.ErrorAs(t, err, &attrErr)
		require.Equal(t, tc.element, attrErr.Element.Local)
		require.Equal(t, tc.attr, attrErr.Attr.Name.Local)
		require.Equal(t, tc.line, attrErr.Line)
	}

	_, err := mpd.ReadFromString(cases[0].input)
	var durErr mpd.ParseDurationError
	require.ErrorAs(t, err, &durErr)
}
