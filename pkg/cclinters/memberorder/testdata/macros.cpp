class Widget {
public:
	Widget();
signals:
	void Changed();
public slots:
	void Update();
private slots:
	void OnTimer();
protected:
	void Event();
private:
	int a;
};

class Slots {
public slots:
	void Update();
	int a;	// want "variable 'a' should stand before the methods in this section, it is after 'Update'"
};

// Not understood by the parser: quiet.
class Object {
	Q_OBJECT
public:
	friend class X;
	void F();
	int a;
};

class Broken {
	void F();
	int + a;
	int b;
};

// A problem in a body does not matter.
class BadBody {
	void F() { if ( }
	int a;	// want "'a' .* 'F'"
};
