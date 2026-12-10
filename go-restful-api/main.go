package main

import (
  "encoding/json"
  "log"
  "math/rand"
  "net/http"
)

// upper and lower bounds for calculating a credit score.

const creditScoreMin = 500
const creditScoreMax = 900

type credit_rating struct {
  CreditRating int `json:"credit_rating"`
}