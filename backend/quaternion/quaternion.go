package quaternion

import "math"

type Quaternion struct {
	X, Y, Z, W float64
}

// Yaw returns the rotation around the Y axis in radians
func (q Quaternion) Yaw() float64 {
	// atan2(2*(w*y + z*x), 1 - 2*(y*y + z*z))
	siny_cosp := 2 * (q.W*q.Y + q.Z*q.X)
	cosy_cosp := 1 - 2*(q.Y*q.Y+q.Z*q.Z)
	return math.Atan2(siny_cosp, cosy_cosp)
}

// In degrees
func (q Quaternion) YawDegrees() float64 {
	return q.Yaw() * (180 / math.Pi)
}
