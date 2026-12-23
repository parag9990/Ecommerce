import fcntl
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import laptop


class GuardTests(unittest.TestCase):
    good = dict(available=2048, swap=4096, free_swap=4096, stall=0, disk=8192, inodes=50000)

    def test_shortages(self):
        for key, value in dict(available=1000, free_swap=25, stall=2, disk=4000, inodes=100).items():
            with self.subTest(key=key):
                self.assertTrue(laptop.blockers({**self.good, key: value}, 192))

    def test_missing(self):
        for key in self.good:
            m = self.good.copy()
            del m[key]
            self.assertTrue(laptop.blockers(m, 192), key)

    def test_no_swap_with_ram(self):
        self.assertFalse(laptop.blockers(dict(self.good, swap=0, free_swap=0), 192))

    def test_lock(self):
        with tempfile.TemporaryDirectory() as tmp, patch.object(laptop, "LOCAL", Path(tmp)), \
                patch.object(laptop, "docker", return_value="desktop-linux"):
            with (Path(tmp) / "preview.lock").open("w") as lock:
                fcntl.flock(lock, fcntl.LOCK_EX)
                with self.assertRaises(BlockingIOError):
                    laptop.main("plan")
            laptop.main("plan")

    def test_replaced_container(self):
        with patch.object(laptop, "inspect", return_value={"Id": "new"}), \
                patch.object(laptop, "docker") as docker:
            with self.assertRaises(SystemExit):
                laptop.stop({laptop.WEB: "old"})
            docker.assert_not_called()

    def test_interrupted_stop(self):
        ids = {laptop.WEB: "web", laptop.READER: "reader"}
        with tempfile.TemporaryDirectory() as tmp, patch.object(laptop, "STATE", Path(tmp)/"ids"), \
                patch.object(laptop, "inspect", side_effect=[{"Id":"web"}, KeyboardInterrupt]), \
                patch.object(laptop, "docker"):
            with self.assertRaises(KeyboardInterrupt):
                laptop.stop(ids)
            self.assertEqual(laptop.json.loads(laptop.STATE.read_text()), {laptop.READER:"reader"})


if __name__ == "__main__":
    unittest.main()
