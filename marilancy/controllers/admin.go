// Author: Arga
// PBI: KF-17
// Sprint: Sprint 2
package controllers

import (
	"net/http"

	"marilancy/config"
	"marilancy/models"

	"github.com/gin-gonic/gin"
)

func AdminDashboardData(c *gin.Context) {
	var totalFreelancers int64
	var totalClients int64
	var totalJobs int64

	config.DB.Model(&models.Freelancer{}).Count(&totalFreelancers)
	config.DB.Model(&models.Client{}).Count(&totalClients)
	config.DB.Model(&models.Job{}).Count(&totalJobs)

	c.JSON(http.StatusOK, gin.H{
		"freelancers": totalFreelancers,
		"clients":     totalClients,
		"jobs":        totalJobs,
	})
}

func GetFreelancers(c *gin.Context) {
	var users []models.Freelancer

	if err := config.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal ambil freelancer"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": users,
	})
}

func GetClients(c *gin.Context) {
	var clients []models.Client

	if err := config.DB.Find(&clients).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal ambil client"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": clients,
	})
}

func DeleteFreelancer(c *gin.Context) {
	id := c.Param("id")

	var user models.Freelancer
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Freelancer tidak ditemukan"})
		return
	}

	config.DB.Delete(&user)

	c.JSON(http.StatusOK, gin.H{
		"msg": "Freelancer berhasil dihapus",
	})
}

func DeleteClient(c *gin.Context) {
	id := c.Param("id")

	var client models.Client
	if err := config.DB.First(&client, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Client tidak ditemukan"})
		return
	}

	config.DB.Delete(&client)

	c.JSON(http.StatusOK, gin.H{
		"msg": "Client berhasil dihapus",
	})
}

func AdminGetJobs(c *gin.Context) {
	var jobs []models.Job

	if err := config.DB.Preload("Client").Find(&jobs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal ambil job"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": jobs,
	})
}

func DeleteJobs(c *gin.Context) {
	id := c.Param("id")

	var job models.Job
	if err := config.DB.First(&job, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job tidak ditemukan"})
		return
	}

	config.DB.Delete(&job)

	c.JSON(http.StatusOK, gin.H{
		"msg": "Job berhasil dihapus",
	})
}
