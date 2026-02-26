package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ServeLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title":  "Login - D3-Mail",
		"apiUrl": getAPIUrl(),
	})
}

func ServeRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{
		"title":  "Register - D3-Mail",
		"apiUrl": getAPIUrl(),
	})
}

func ServeDashboard(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title":  "Dashboard - D3-Mail",
		"apiUrl": getAPIUrl(),
	})
}

func ServeSettings(c *gin.Context) {
	c.HTML(http.StatusOK, "settings.html", gin.H{
		"title":  "Settings - D3-Mail",
		"apiUrl": getAPIUrl(),
	})
}

func ServeDomains(c *gin.Context) {
	c.HTML(http.StatusOK, "domains.html", gin.H{
		"title":  "Domains - D3-Mail",
		"apiUrl": getAPIUrl(),
	})
}

func ServeTemplates(c *gin.Context) {
	c.HTML(http.StatusOK, "templates.html", gin.H{
		"title":  "Templates - D3-Mail",
		"apiUrl": getAPIUrl(),
	})
}

func ServeCampaigns(c *gin.Context) {
	c.HTML(http.StatusOK, "campaigns.html", gin.H{
		"title":  "Campaigns - D3-Mail",
		"apiUrl": getAPIUrl(),
	})
}

func ServeSubscribers(c *gin.Context) {
	c.HTML(http.StatusOK, "subscribers.html", gin.H{
		"title":  "Subscribers - D3-Mail",
		"apiUrl": getAPIUrl(),
	})
}

func ServeLists(c *gin.Context) {
	c.HTML(http.StatusOK, "lists.html", gin.H{
		"title":  "Lists - D3-Mail",
		"apiUrl": getAPIUrl(),
	})
}

func getAPIUrl() string {
	return "http://localhost:8080"
}
