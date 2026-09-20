// Package geo provides distance helpers for matchmaking.
//
// Haversine distance between two lat/lng points and a bounding box for a
// radius, used to pre-filter candidates in SQL before exact ranking. If the
// database moves to PostGIS this package shrinks to type definitions.
package geo
