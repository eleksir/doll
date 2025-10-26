package doll

// Instance global variable that contains all variables defined in jsons describing hosts, host groups and services.
var Instance map[string]any

// Facts global variable that contains all data that host provides us with.
// TODO: think about struct format for this data. As log as it is machine-written encoding/json must be used.
var Facts map[string]any

/* vim: set ft=go noet ai ts=4 sw=4 sts=4: */
