/// \todo doxygen want "^todo doxygen want"
/// @todo doxygen want "^todo doxygen want"
//! TODO doxygen want "^TODO doxygen want"
/**
 * @todo in a block
 * want:-1 "^todo in a block$"
 * \todolist is something else
 */
struct S {
	int a; ///< FIXME trailing want "^FIXME trailing"
	int b; /**< XXX trailing */ // want "^XXX trailing$"
};
auto raw = R"(
// TODO: not a comment
)";
/* TODO */ // want "^TODO$"
