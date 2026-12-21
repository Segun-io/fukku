package flows

import (
	"context"
	"fmt"
	"slices"

	"github.com/segun-io/fukku/internal/arr"
)

// recheckRows sends rows to the app's re-check and returns its answers, in the order sent.
//
// Both apps refuse the whole re-check when they cannot parse the name of one file that is
// sent with its title (arr.IsUnparseablePath), though their imports take such a file with the
// title as given. On that refusal the rows go one at a time, and a row the app refuses is
// answered as follows:
//
//   - Sonarr, a row with episodes: re-checked without its episodes, which Sonarr answers. The
//     episodes and season that were sent go back onto the answer, without the "Episodes not
//     selected" rejection that the re-check without them brings.
//   - Radarr, a row with a film: Radarr re-checks nothing without the film, so there is no
//     verdict. The row stays as sent (the verdict of Radarr's proposal), without the
//     "Unknown Movie" rejection of that proposal, and marked Unchecked: its warning
//     not_checked asks the user to confirm it, as Radarr did not.
func recheckRows(ctx context.Context, imp arr.Importer, rows []arr.Row) ([]arr.Row, error) {
	fresh, err := imp.Recheck(ctx, rows)
	if err == nil || !arr.IsUnparseablePath(err) {
		return fresh, err
	}
	out := make([]arr.Row, 0, len(rows))
	for _, r := range rows {
		fresh, err := imp.Recheck(ctx, []arr.Row{r})
		if err != nil && arr.IsUnparseablePath(err) {
			fresh, err = recheckUnparseable(ctx, imp, r)
		}
		if err != nil {
			return nil, err
		}
		if len(fresh) != 1 {
			return nil, fmt.Errorf("the answer has %d item(s) for 1 row", len(fresh))
		}
		out = append(out, fresh[0])
	}
	return out, nil
}

// recheckUnparseable answers one row the app refused because it cannot parse its name.
func recheckUnparseable(ctx context.Context, imp arr.Importer, r arr.Row) ([]arr.Row, error) {
	switch {
	case r.SeriesID > 0 && len(r.EpisodeIDs) > 0:
		bare := r
		bare.EpisodeIDs = nil
		fresh, err := imp.Recheck(ctx, []arr.Row{bare})
		if err != nil || len(fresh) != 1 {
			return fresh, err
		}
		fresh[0].EpisodeIDs = slices.Clone(r.EpisodeIDs)
		fresh[0].SeasonNumber = r.SeasonNumber
		fresh[0].Rejections = without(fresh[0].Rejections, arr.ReasonEpisodesNotSelected)
		return fresh, nil
	case r.MovieID > 0:
		r.Rejections = without(r.Rejections, arr.ReasonUnknownMovie)
		r.Unchecked = true
		return []arr.Row{r}, nil
	}
	return nil, fmt.Errorf("%s: the app cannot parse the file's name", r.Path)
}

func without(rs []arr.Rejection, reason string) []arr.Rejection {
	return slices.DeleteFunc(slices.Clone(rs), func(j arr.Rejection) bool { return j.Reason == reason })
}
