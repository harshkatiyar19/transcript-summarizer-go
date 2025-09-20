package handlers

import (
	"context"
	"example/web-service-gin/db"
	"example/web-service-gin/dto"
	"example/web-service-gin/envVar"
	"example/web-service-gin/models"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"google.golang.org/genai"

	"log"
)

func CreateSummary(c *gin.Context) {
	var newSummaryReq dto.SummaryRequestDto
	id := c.Param("uid")
	err := c.ShouldBindJSON(&newSummaryReq)
	errorMsg400(err, c)

	//env :=
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	model := envVar.LoadConfig().MODELS

	config := &genai.GenerateContentConfig{
		SystemInstruction: genai.NewContentFromText("You are an AI assistant that processes meeting transcripts. Always follow the user's custom instructions when transforming the transcript.", genai.RoleModel),
	}

	result, _ := client.Models.GenerateContent(
		ctx,
		model,
		genai.Text("Transcript:\n"+newSummaryReq.OriginalTranscript+
			"\n\nInstructions:\n"+newSummaryReq.CustomInstruction+
			"\n\nNow process the transcript strictly as per the instructions and return only the result."),
		config,
	)

	briefing := result.Text()
	summaryRes := dto.SummaryResponseDto{
		Title:              newSummaryReq.Title,
		OriginalTranscript: newSummaryReq.OriginalTranscript,
		Brief:              briefing,
	}

	c.JSON(http.StatusCreated, gin.H{"summary": summaryRes})
	intId, err := strconv.ParseUint(id, 10, 64) // base 10, 64 bits
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Cast to uint
	var uintId uint = uint(intId)
	go InsertSummary(newSummaryReq, briefing, uintId)
}
func InsertSummary(newSummaryReq dto.SummaryRequestDto, briefing string, id uint) {
	summary := models.Summary{
		Title:              newSummaryReq.Title,
		OriginalTranscript: newSummaryReq.OriginalTranscript,
		CustomInstruction:  newSummaryReq.CustomInstruction,
		Brief:              briefing,
		UserID:             id,
	}
	err := db.Db.Create(&summary).Error
	if err != nil {
		log.Println("Failed to insert summary:", err)
	} else {
		log.Println("datainserted")
	}

}

func GetAllSummaryListByUser(c *gin.Context) {
	id := c.Param("uid")
	log.Println(id)
	//var summaries []models.Summary
	//result := db.Db.Where("user_id = ?", id).Find(&summaries)
	var summaries []dto.SummaryListDto

	result := db.Db.Table("summaries").
		Select("summary_id, title, updated_at").
		Where("user_id = ?", id).
		Order("updated_at DESC").
		Scan(&summaries)

	errorMsg500(result.Error, c)
	log.Println(summaries)

	c.JSON(http.StatusOK, summaries)
}

func GetAllSummaryById(c *gin.Context) {
	id := c.Param("id")
	uid := c.Param("uid")

	//var summaries []models.Summary
	//result := db.Db.Where("user_id = ?", id).Find(&summaries)
	var summaries dto.SummaryResponseDto

	result := db.Db.Table("summaries").
		Select("title AS title, transcript AS transcript, brief AS brief").
		Where("user_id = ?", uid).Where("summary_id = ?", id).
		Scan(&summaries)

	errorMsg500(result.Error, c)
	log.Println(summaries)
	c.JSON(http.StatusOK, summaries)
}
