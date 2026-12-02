// Copyright 2013, 2014 Peter Vasil, Tomo Krajina. All
// rights reserved. Use of this source code is governed
// by a BSD-style license that can be found in the
// LICENSE file.

package gpx

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToRad(t *testing.T) {
	radVal := ToRad(360)
	if radVal != math.Pi*2 {
		t.Errorf("Test failed: %f", radVal)
	}
}

func TestElevationAngle(t *testing.T) {
	loc1 := Point{Latitude: 52.5113534275, Longitude: 13.4571944922, Elevation: *NewNullableFloat64(59.26)}
	loc2 := Point{Latitude: 52.5113568641, Longitude: 13.4571697656, Elevation: *NewNullableFloat64(65.51)}

	elevAngleA := ElevationAngle(loc1, loc2, false)
	elevAngleE := 74.65347905197362

	if math.Abs(elevAngleE-elevAngleA) > 1e-5 {
		t.Errorf("Elevation angle expected: %f, actual: %f", elevAngleE, elevAngleA)
	}
}

func TestMaxSpeed(t *testing.T) {
	t.Parallel()

	maxSpeed := CalcMaxSpeed([]SpeedsAndDistances{
		{Speed: 5.0, Distance: 508.674260463},
		{Speed: 4.0, Distance: 593.443625286},
		{Speed: 6.0, Distance: 523.841129461},
		{Speed: 1.0, Distance: 489.306355103},
	})
	assert.Equal(t, 6.0, maxSpeed)
}

func TestDistanceSymmetry(t *testing.T) {
	t.Parallel()

	d2Forward := Distance2D(45.0, 10.0, 45.19, 10.19, false)
	d2Reverse := Distance2D(45.19, 10.19, 45.0, 10.0, false)
	assert.Equal(t, d2Forward, d2Reverse)

	ele1 := *NewNullableFloat64(100.0)
	ele2 := *NewNullableFloat64(150.0)
	d3Forward := Distance3D(45.0, 10.0, ele1, 45.19, 10.19, ele2, false)
	d3Reverse := Distance3D(45.19, 10.19, ele2, 45.0, 10.0, ele1, false)
	assert.Equal(t, d3Forward, d3Reverse)
}
