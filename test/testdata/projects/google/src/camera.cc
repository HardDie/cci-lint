#include "camera.h"

void Camera::Move(double x) {

  scale_ = x * 1.f + .5;  
}

void Camera::Zoom() { scale_ = scale_ * 2.0 + scale_ * 3.0 + scale_ * 4.0 + scale_; }
