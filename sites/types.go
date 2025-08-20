package sites

import (
	"strings"
	"time"
)

type Channel struct {
	Description string      `json:"description"`
	Identifier  string      `json:"identifier"`
	Tariff      string      `json:"tariff"`
	Type        ChannelType `json:"type"`
}

type ChannelType string

type Date time.Time

type Descriptor string

type PriceResolution int

type PriceInterval struct {
	PriceIntervalCurrent
	PriceIntervalForecast
	PriceIntervalForward

	ChannelType ChannelType       `json:"channelType"`
	Date        Date              `json:"date"`
	Descriptor  Descriptor        `json:"descriptor"`
	Duration    PriceResolution   `json:"duration"`
	EndTime     time.Time         `json:"endTime"`
	PerKwh      float64           `json:"perKwh"`
	Renewables  float64           `json:"renewables"`
	NEMTime     time.Time         `json:"nemTime"`
	StartTime   time.Time         `json:"startTime"`
	SpotPerKwh  float64           `json:"spotPerKwh"`
	SpikeStatus SpikeStatus       `json:"spikeStatus"`
	Type        PriceIntervalType `json:"type"`
}

type PriceIntervalCurrent struct {
	Estimate bool `json:"estimate"`
}

type PriceIntervalForecast struct {
	AdvancedPriced PriceIntervalAdvanced `json:"advancedPrice"`
}

type PriceIntervalForward struct {
	Range PriceIntervalRange `json:"range"`
}

type PriceIntervalAdvanced struct {
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Predicted float64 `json:"predicted"`
}

type PriceIntervalRange struct {
	Max float64 `json:"max"`
	Min float64 `json:"min"`
}

type SpikeStatus string

type PriceIntervalType string

type Site struct {
	ActiveFrom     *Date              `json:"activeFrom"`
	Channels       []Channel          `json:"channels"`
	ClosedOn       *Date              `json:"closedOn"`
	ID             string             `json:"id"`
	IntervalLength SiteIntervalLength `json:"intervalLength"`
	Network        string             `json:"network"`
	NMI            string             `json:"nmi"`
	Status         SiteStatus         `json:"status"`
}

type SiteIntervalLength int

type SiteStatus string

type Usage struct {
	ChannelIdentifier string      `json:"channelIdentifier"`
	ChannelType       ChannelType `json:"channelType"`

	//Cost is the total cost of your consumption or generation for this period
	// - includes GST.
	Cost float64 `json:"cost"`

	Date        Date          `json:"date"`
	Descriptor  Descriptor    `json:"descriptor"`
	Duration    UsageDuration `json:"duration"`
	EndTime     time.Time     `json:"endTime"`
	Kwh         float64       `json:"kwh"`
	NEMTime     time.Time     `json:"nemTime"`
	PerKwh      float64       `json:"perKwh"`
	Renewables  float64       `json:"renewables"`
	Quality     UsageQuality  `json:"quality"`
	Type        UsageType     `json:"type"`
	SpikeStatus SpikeStatus   `json:"spikeStatus"`
	SpotPerKwh  float64       `json:"spotPerKwh"`
	StartTime   time.Time     `json:"startTime"`
}

type UsageDuration int

type UsageQuality string

type UsageType string

const (
	ChannelStatusActive  SiteStatus = "active"
	ChannelStatusClosed  SiteStatus = "closed"
	ChannelStatusPending SiteStatus = "pending"

	ChannelTypeControlledLoad ChannelType = "controlledLoad"
	ChannelTypeFeedIn         ChannelType = "feedIn"
	ChannelTypeGeneral        ChannelType = "general"

	DescriptorExtremelyLow Descriptor = "extremelyLow"
	DescriptorHigh         Descriptor = "high"
	DescriptorLow          Descriptor = "low"
	DescriptorNeutral      Descriptor = "neutral"
	DescriptorNegative     Descriptor = "negative"
	DescriptorSpike        Descriptor = "spike"
	DescriptorVeryLow      Descriptor = "veryLow"

	PriceIntervalTypeActualInterval   PriceIntervalType = "ActualInterval"
	PriceIntervalTypeCurrentInterval  PriceIntervalType = "CurrentInterval"
	PriceIntervalTypeForecastInterval PriceIntervalType = "ForecastInterval"

	PriceResolution5  PriceResolution = 5
	PriceResolution30 PriceResolution = 30

	SiteIntervalLength5  SiteIntervalLength = 5
	SiteIntervalLength30 SiteIntervalLength = 30

	SpikeStatusNone      SpikeStatus = "none"
	SpikeStatusPotential SpikeStatus = "potential"
	SpikeStatusSpike     SpikeStatus = "spike"

	UsageDuration5  UsageDuration = 5
	UsageDuration15 UsageDuration = 15
	UsageDuration30 UsageDuration = 30

	UsageQualityBillable  UsageQuality = "billable"
	UsageQualityEstimated UsageQuality = "estimated"
)

func (d *Date) Time() time.Time {
	return time.Time(*d)
}

func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return err
	}
	*d = Date(t)
	return nil
}
