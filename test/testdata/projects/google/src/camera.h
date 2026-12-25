#pragma once

class Camera {
  int position_;

 public:
  void Move(double x);

 private:
  double scale_;
  void Reset();

 protected:
  void Zoom();
};
