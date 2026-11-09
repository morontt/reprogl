package tracking

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/xelbot/yetacache"
	"xelbot.com/reprogl/container"
	"xelbot.com/reprogl/models"
	"xelbot.com/reprogl/models/repositories"
	"xelbot.com/reprogl/utils"
	"xelbot.com/reprogl/utils/queue"
	trackmodels "xelbot.com/reprogl/utils/tracking/models"
)

var (
	trackingCache  *yetacache.Cache[string, int8]
	regexpVersions = regexp.MustCompile(`(.*\/\d+\.\d+\.)\d+\.\d+$`)
)

func init() {
	trackingCache = yetacache.New[string, int8](container.TrackExpiration, container.CleanUpInterval)
}

func CreateActivity(req *http.Request) *trackmodels.Activity {
	ip := net.ParseIP(container.RealRemoteAddress(req))
	if ip == nil {
		return nil
	}

	activity := &trackmodels.Activity{
		Time:         utils.MicroTime(time.Now()),
		IsCDN:        container.IsCDN(req),
		Addr:         ip,
		UserAgent:    callousVersions(req.UserAgent()),
		RequestedURI: utils.EllipticalTruncate(req.URL.RequestURI(), 128),
		Method:       req.Method,
		IsBot:        trackmodels.IsBot(req.UserAgent()),
	}

	setupBrowserPassiveFingerprint(req, activity)

	return activity
}

func SaveActivity(activity *trackmodels.Activity, app *container.Application) {
	if activity.IsInternalRequest() && activity.Status == http.StatusOK {
		return
	}

	location, err := findLocationByIP(activity.Addr, app)
	if err == nil {
		activity.LocationID = location.ID
	}

	activity.IsJS = strings.HasPrefix(activity.RequestedURI, "/trk/")

	if !trackingCache.Has(activity.FingerPrint) ||
		activity.Status != http.StatusOK ||
		(activity.Method != "GET" && !activity.IsJS) {

		jsonBody, err := json.Marshal(activity)
		if err != nil {
			app.LogError(err)
			return
		}

		err = app.Queue.Put(queue.TaskTrackingActivity, jsonBody)
		if err != nil {
			app.LogError(err)
			return
		}

		trackingCache.Set(activity.FingerPrint, 1, yetacache.DefaultTTL)
	}
}

func findLocationByIP(ip net.IP, app *container.Application) (*models.Geolocation, error) {
	ipKey := ipAddrKey(ip)

	cache := app.GetIntCache()
	if locationID, found := cache.Get(ipKey); found {
		app.InfoLog.Printf("[CACHE] IP %s HIT\n", ip.String())

		return &models.Geolocation{IpAddr: ip.String(), ID: locationID}, nil
	} else {
		app.InfoLog.Printf("[CACHE] IP %s MISS\n", ip.String())
	}

	geolocationRepo := repositories.GeolocationRepository{DB: app.DB}
	location, err := geolocationRepo.FindByIP(ip)
	if err != nil {
		if errors.Is(err, models.RecordNotFound) {
			err2 := app.Queue.Put(
				queue.TaskCheckGeoLocation,
				fmt.Appendf(make([]byte, 0), "{\"ip\":\"%s\"}", ip.String()),
			)
			if err2 != nil {
				app.LogError(err2)
			}
		}

		return nil, err
	}

	cache.Set(ipKey, location.ID, 168*time.Hour)

	return location, nil
}

func setupBrowserPassiveFingerprint(req *http.Request, a *trackmodels.Activity) {
	a.FingerPrint = container.MD5(
		fmt.Sprintf(
			"%s:%s:%s:%d",
			a.UserAgent,
			a.Addr.String(),
			req.URL.RequestURI(),
			a.Status,
		),
	)
}

func ipAddrKey(ip net.IP) string {
	return "IP_" + ip.String()
}

func callousVersions(agentName string) string {
	parts := strings.Split(agentName, " ")
	for idx, part := range parts {
		parts[idx] = regexpVersions.ReplaceAllString(part, "${1}x.x")
	}

	return strings.Join(parts, " ")
}
