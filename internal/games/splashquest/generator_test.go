package splashquest

import "testing"

func TestGenerateSessionAllGrades(t *testing.T) {
	for _, g := range AllGrades {
		for _, sub := range []Subject{SubjectMath, SubjectEnglish} {
			sess, err := GenerateSession(g, sub, ModeBubble, 8)
			if err != nil {
				t.Fatalf("grade %s subject %s failed: %v", g, sub, err)
			}
			if len(sess.Questions) != 8 {
				t.Fatalf("expected 8 questions, got %d", len(sess.Questions))
			}
			for _, q := range sess.Questions {
				found := false
				for _, c := range q.Choices {
					if c == q.Answer {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("grade %s %s answer %q missing from choices %v", g, sub, q.Answer, q.Choices)
				}
			}
		}
	}
}
