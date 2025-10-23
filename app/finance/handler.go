package finance

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/siriphun/proc-finance/app/finance/serializer"
	"github.com/siriphun/proc-finance/app/finance/types"
)

type Handler struct {
	proc *Processor
}

func NewHandler(proc *Processor) *Handler {
	return &Handler{proc: proc}
}

func (h *Handler) Calculate(ctx *gin.Context) {
	var txns []types.Transaction
	if err := ctx.ShouldBindJSON(&txns); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	income, expense, total := h.proc.CalculateSummary(txns)

	ctx.JSON(http.StatusOK, serializer.SummaryResponse{
		Income:  income,
		Expense: expense,
		Total:   total,
	})

}
