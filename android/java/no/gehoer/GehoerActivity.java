package no.gehoer;

import android.app.NativeActivity;
import android.os.Bundle;
import android.view.WindowInsets;
import android.view.WindowInsetsController;

/**
 * Gehør runs as a NativeActivity. This adds one thing: the system bars are
 * hidden while playing, and come back only on a swipe in from the edge
 * ("immersive sticky"). A finger on the lowest piano keys therefore cannot
 * go home by mistake: the first swipe up shows the bar, the second goes home.
 */
public class GehoerActivity extends NativeActivity {
    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        immersive();
    }

    @Override
    public void onWindowFocusChanged(boolean focus) {
        super.onWindowFocusChanged(focus);
        if (focus) immersive();
    }

    private void immersive() {
        WindowInsetsController c = getWindow().getInsetsController();
        if (c == null) return;
        c.setSystemBarsBehavior(WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE);
        c.hide(WindowInsets.Type.systemBars());
    }
}
