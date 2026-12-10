import unittest
from evaluate import evaluate

def row(i, expected, observed, reason=""):
    return dict(id=str(i), expected=expected, observed=observed, reason=reason)

class Gates(unittest.TestCase):
    def test_no_data(self):
        self.assertEqual(evaluate([], [], "synthetic")["status"], "NO_DATA")
    def test_thresholds_and_explanation(self):
        groups=[row(i,"A","A" if i<95 else "B","rule difference" if i>=95 else "") for i in range(100)]
        rules=[row(i,i<20,i<16 or 20<=i<32) for i in range(100)]
        r=evaluate(groups,rules,"synthetic")
        self.assertEqual(r["group"]["agreement"],.95)
        self.assertTrue(r["group"]["m1_gate"])
        self.assertFalse(r["group"]["m3_gate"])
        self.assertEqual(r["rules"]["false_positive_rate"],.15)
        self.assertEqual(r["rules"]["recall"],.8)
        self.assertEqual(r["status"],"SYNTHETIC_ONLY")
        groups[-1]["reason"]=""
        self.assertFalse(evaluate(groups,rules,"synthetic")["group"]["m1_gate"])
    def test_duplicate_and_bad_types(self):
        for groups,rules in [([row(1,"A","A"),row(1,"B","B")],[]),([], [row(1,1,True)])]:
            with self.assertRaises(ValueError):
                evaluate(groups,rules,"synthetic")
    def test_zero_denominator(self):
        r=evaluate([row(1,"A","A")],[row(1,True,True)],"synthetic")
        self.assertIsNone(r["rules"]["false_positive_rate"])
        self.assertFalse(r["rules"]["gate"])
    def test_external_not_certified(self):
        r=evaluate([row(1,"A","A")],[row(1,True,True),row(2,False,False)],"external_unverified")
        self.assertEqual(r["status"],"EXTERNAL_UNVERIFIED")
if __name__=="__main__":
    unittest.main()
