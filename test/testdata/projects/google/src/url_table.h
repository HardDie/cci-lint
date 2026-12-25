// A table of addresses, as in
// https://google.github.io/styleguide/cppguide.html#Structs_vs._Classes_and_more

#ifndef DEMO_SRC_URL_TABLE_H_
#define DEMO_SRC_URL_TABLE_H_

#define DEMO_ROUND(x) ((x) + 0.5)

namespace demo {

inline constexpr int kDaysInAWeek = 7;
const int kAndroid8_0_0 = 24;

enum class UrlTableError {
  kOk = 0,
  kOutOfMemory,
};

// The variables of a struct may stand first and have no underscore.
struct UrlTableProperties {
  static constexpr char kTag[] = "table";

  int num_entries = 0;
  double load = 0.5;
  static int pool;

  bool IsEmpty() const { return num_entries == 0; }
};

template <typename T>
struct IsUrlTable {
  using type = T;
  static constexpr bool value = false;
};

template <typename T>
inline constexpr bool is_url_table_v = IsUrlTable<T>::value;

template <typename T>
concept Sized = requires(const T& t) { t.size(); };

class Table {
 public:
  Table() = default;
  Table(const Table&) = delete;
  Table& operator=(const Table&) = delete;
  virtual ~Table() = default;

  virtual UrlTableError AddEntry(const char* url) = 0;
};

class UrlTable final : public Table {
 public:
  using value_type = const char*;
  using EntryList = const char* const*;
  friend class UrlTableTester;

  static constexpr int kMaxEntries = 16;

  explicit UrlTable(int count) : count_(count) {}
  ~UrlTable() override = default;

  UrlTableError AddEntry(const char* url) override;
  double GetLoad() const;

  int count() const { return count_; }
  void set_count(int count) { count_ = count; }

  friend bool operator==(const UrlTable& a, const UrlTable& b) {
    return a.count_ == b.count_;
  }

 private:
  void Clear();

  const int kMaxAllowedConnections = 3;
  int count_;
  value_type entries_[kMaxEntries] = {};
  static UrlTable* pool_;
};

// TODO: bug 12345678 - Remove this after the next release.
// TODO(bug 12345): remove the "Last visitors" feature.
template <typename T, int kMaxAttempts>
int CountAll(const T& table, int start) {
  return start + table.count() * kMaxAttempts;
}

}  // namespace demo

#endif  // DEMO_SRC_URL_TABLE_H_
