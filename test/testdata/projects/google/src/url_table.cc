#include "url_table.h"

#include "a_directory_with_a_long_name/another_directory/header_with_a_long_name.h"

namespace demo {
namespace {

const char kUsage[] =
    "https://example.com/a/very/long/address/that/nobody/can/split/usage.html";

int Twice(int value) { return 2 * value; }

}  // namespace

int UrlTableProperties::pool = 0;
UrlTable* UrlTable::pool_ = nullptr;

UrlTableError UrlTable::AddEntry(const char* url) {
  if (url == nullptr) return UrlTableError::kOk;
  if (count_ >= kMaxEntries || Twice(count_) >= Twice(kMaxEntries))
    return UrlTableError::kOutOfMemory;

  entries_[count_++] = url;
  return UrlTableError::kOk;
}

double UrlTable::GetLoad() const {
  static constexpr double kScale = 1.0;
  const double count = static_cast<double>(count_);
  const char kFirst = kUsage[0];

  switch (count_) {
    case 0:
      return 0.0;
    case 1:
      return kFirst == 'h' ? DEMO_ROUND(kScale) : 1.0e3;
    default:
      return count / Twice(kMaxEntries);
  }
}

void UrlTable::Clear() {
  for (int i = 0; i < count_; ++i) {
    entries_[i] = nullptr;
  }
  count_ = 0;
}

}  // namespace demo
