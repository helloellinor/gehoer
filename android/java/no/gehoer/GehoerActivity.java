package no.gehoer;

import android.app.AlertDialog;
import android.app.NativeActivity;
import android.Manifest;
import android.app.AlarmManager;
import android.app.PendingIntent;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.res.Configuration;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.LocaleList;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.window.OnBackInvokedCallback;
import android.window.OnBackInvokedDispatcher;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.net.HttpURLConnection;
import java.net.URL;
import java.util.concurrent.atomic.AtomicInteger;

/**
 * Gehør runs as a NativeActivity. This adds one thing: the system bars are
 * hidden while playing, and come back only on a swipe in from the edge
 * ("immersive sticky"). A finger on the lowest piano keys therefore cannot
 * go home by mistake: the first swipe up shows the bar, the second goes home.
 */
public class GehoerActivity extends NativeActivity {
    @Override
    protected void onCreate(Bundle saved) {
        // before the game starts, which is in super.onCreate
        readTheme(getResources().getConfiguration());
        super.onCreate(saved);
        immersive();
        askForNewer();
        takeIntent(getIntent());
        // the reminder for gjentaking needs leave to show itself
        if (checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 1);
        }
    }

    /*
     * Leaving. The game can start only once in a process: raylib's loop
     * does not end when the activity is destroyed. It waits for an event
     * that never comes, the main thread waits for the loop in
     * super.onDestroy, and the next start stood on a blank screen.
     *
     * So the activity is kept as long as it can be. Opened from the home
     * screen it always was, for there Android itself only puts it behind.
     * Opened in another way (the reminder's notification, "Open" in the
     * installer), a back from home finishes it, by finishAfterTransition.
     */
    @Override
    public void finishAfterTransition() {
        if (!moveTaskToBack(true)) super.finishAfterTransition();
    }

    /**
     * Destroyed all the same: the process goes with the activity, and the
     * next start gets a new one. What is saved is whole, for a file is
     * written beside the old and then renamed (internal/files/saved.go).
     */
    @Override
    protected void onDestroy() {
        android.os.Process.killProcess(android.os.Process.myPid());
        super.onDestroy(); // not reached: it would wait for ever
    }

    /**
     * Tells the player that the game has nothing to draw on, in a dialog,
     * which Android draws, and closes the app when it is put away. Called
     * from the native side, once (noPicture in cmd/gehoer/main_android.go).
     */
    public void noPicture(String text, String button) {
        int look = dark ? android.R.style.Theme_DeviceDefault_Dialog_Alert
            : android.R.style.Theme_DeviceDefault_Light_Dialog_Alert;
        runOnUiThread(() -> {
            if (isFinishing()) return;
            new AlertDialog.Builder(this, look)
                .setMessage(text)
                .setPositiveButton(button, null) // it only goes away
                .setOnDismissListener(d -> finishAndRemoveTask())
                .show();
        });
    }

    /*
     * The theme. The activity keeps running when the phone turns dark or
     * light (uiMode in the manifest's configChanges), and is told here.
     */
    private volatile boolean dark;

    @Override
    public void onConfigurationChanged(Configuration now) {
        super.onConfigurationChanged(now);
        readTheme(now);
    }

    private void readTheme(Configuration c) {
        int night = c.uiMode & Configuration.UI_MODE_NIGHT_MASK;
        dark = night == Configuration.UI_MODE_NIGHT_YES;
    }

    /** Whether the phone is dark. Called from the native side, each frame. */
    public boolean isDark() {
        return dark;
    }

    /**
     * The phone's languages, «fr-CA,en-US», in the person's own order; one
     * set for this app alone comes first (Android 13). The game chooses
     * among them (internal/localization/device.go). Called from the native
     * side.
     *
     * The list is LocaleList's. The one in the Configuration will not do:
     * Android moves a language it has texts in itself to the front, so
     * nynorsk before English turns to English.
     */
    public String languages() {
        return LocaleList.getDefault().toLanguageTags();
    }

    /*
     * A new version. The app given out from the site (publiser-nett.sh)
     * asks the site once each start for the number of the newest; when it is
     * higher than its own, the game shows a button that fetches it in the
     * browser, which hands it to the phone to install. An app from a store
     * is kept up to date by the store, and does not ask.
     */
    // the site asked: GEHOER_DOMAIN, baked in when package-android.sh
    // builds the app (it rewrites this line); "": no site is asked
    private static final String DOMAIN = "";
    // the sites, the first that answers: the domain, in the folder
    // publish-test.sh and release.sh lay the files out in
    private static final String[] SITES = {
        "https://" + DOMAIN + "/ellinorlinnea/gehoer/",
    };
    private volatile boolean newer;
    private volatile String newerUrl; // the new version's file, named by its version

    private void askForNewer() {
        if (DOMAIN.isEmpty()) return;
        try {
            String from = getPackageManager().getInstallSourceInfo(getPackageName()).getInstallingPackageName();
            if ("com.android.vending".equals(from) || "org.fdroid.fdroid".equals(from)) return;
        } catch (Exception e) {
            return;
        }
        new Thread(() -> {
            long own;
            try {
                own = getPackageManager().getPackageInfo(getPackageName(), 0).getLongVersionCode();
            } catch (Exception e) {
                return;
            }
            for (String site : SITES) {
                try {
                    HttpURLConnection c = (HttpURLConnection) new URL(site + "versjon.txt").openConnection();
                    c.setConnectTimeout(5000);
                    c.setReadTimeout(5000);
                    c.setUseCaches(false);
                    try (BufferedReader r = new BufferedReader(new InputStreamReader(c.getInputStream()))) {
                        // the number, then the file's name (Gehoer-1.0.N.apk)
                        long n = Long.parseLong(r.readLine().trim());
                        String file = r.readLine();
                        newerUrl = site + (file != null && !file.trim().isEmpty() ? file.trim() : "Gehoer.apk");
                        newer = n > own;
                        return;
                    } finally {
                        c.disconnect();
                    }
                } catch (Exception e) {
                    // this site did not answer: the next
                }
            }
        }).start();
    }

    /*
     * The reminder's notification opens gjentaking (Paaminning). The intent
     * comes at the start, or, with the game already open, to onNewIntent;
     * the game takes it on its next frame.
     */
    static final String REVIEW = "gjentaking";
    private volatile boolean review;

    @Override
    protected void onNewIntent(Intent i) {
        super.onNewIntent(i);
        setIntent(i);
        takeIntent(i);
    }

    private void takeIntent(Intent i) {
        if (i != null && i.getBooleanExtra(REVIEW, false)) {
            review = true;
            i.removeExtra(REVIEW); // once: not again when the activity is made anew
        }
    }

    /** Whether gjentaking was asked for since it was last asked. Called from the native side, each frame. */
    public boolean takeReview() {
        boolean r = review;
        review = false;
        return r;
    }

    /** Whether the site has a newer version. Called from the native side. */
    public boolean hasNewer() {
        return newer;
    }

    /** Fetches the newer version in the browser. Called from the native side. */
    public void fetchNewer() {
        runOnUiThread(() -> {
            try {
                if (newerUrl != null) startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(newerUrl)));
            } catch (Exception e) {
                // no browser: nothing to do
            }
        });
    }

    /**
     * Set the reminder for gjentaking at the given time (ms since 1970), or
     * take it away when the time is 0. Called from the native side.
     */
    public void remind(long at, String title, String text) {
        AlarmManager am = getSystemService(AlarmManager.class);
        if (am == null) return;
        Intent i = new Intent(this, Paaminning.class).putExtra("title", title).putExtra("text", text);
        PendingIntent pi = PendingIntent.getBroadcast(this, 1, i,
            PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        am.cancel(pi);
        if (at > 0) am.set(AlarmManager.RTC_WAKEUP, at, pi);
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

    /*
     * Back, by the gesture, the bar's button or a key. Since Android 13 it
     * goes to the callbacks the app has registered. While the game has a
     * screen to go back from, one is registered, and counts the backs for
     * the game to take each frame; on the home screen there is none, and
     * back leaves the app, as it should. A key reaches the game as well,
     * which lets it lie (callbackBack in cmd/gehoer/main_android.go).
     */
    private final AtomicInteger backs = new AtomicInteger();
    private OnBackInvokedCallback back;
    private boolean backOn;

    /** Whether the game has a screen to go back from. Called from the native side. */
    public void wantBack(boolean want) {
        if (Build.VERSION.SDK_INT < 33) return; // there the back reaches the game as a key
        runOnUiThread(() -> {
            if (want == backOn) return;
            backOn = want;
            if (back == null) back = backs::incrementAndGet;
            OnBackInvokedDispatcher d = getOnBackInvokedDispatcher();
            if (want) d.registerOnBackInvokedCallback(OnBackInvokedDispatcher.PRIORITY_DEFAULT, back);
            else d.unregisterOnBackInvokedCallback(back);
        });
    }

    /** How many backs came since it was last asked. Called from the native side, each frame. */
    public int takeBacks() {
        return backs.getAndSet(0);
    }

    /**
     * A short buzz from the game: 0 a right answer, 1 a combo, a star or a
     * record, 2 a wrong answer. Called from the native side.
     */
    public void haptic(int kind) {
        Vibrator v = getSystemService(Vibrator.class);
        if (v == null || !v.hasVibrator()) return;
        int effect = VibrationEffect.EFFECT_TICK;
        if (kind == 1) effect = VibrationEffect.EFFECT_HEAVY_CLICK;
        if (kind == 2) effect = VibrationEffect.EFFECT_DOUBLE_CLICK;
        v.vibrate(VibrationEffect.createPredefined(effect));
    }

    /**
     * The type (AudioDeviceInfo.TYPE_…) of the sound output with this id,
     * 0 when there is none. Called from the native side, by the audio
     * debug build.
     */
    public int outputType(int id) {
        android.media.AudioManager am =
            getSystemService(android.media.AudioManager.class);
        int outputs = android.media.AudioManager.GET_DEVICES_OUTPUTS;
        for (android.media.AudioDeviceInfo d : am.getDevices(outputs)) {
            if (d.getId() == id) return d.getType();
        }
        return 0;
    }

    /*
     * Sound. While Gehør is in front it holds the audio focus, like any
     * player: music elsewhere on the phone (Auxio, or the Mac it sends to)
     * pauses, so the notes are heard alone; when Gehør goes away the focus is
     * given back and the music goes on by itself.
     */
    private android.media.AudioFocusRequest focus;

    @Override
    protected void onResume() {
        super.onResume();
        android.media.AudioManager am = getSystemService(android.media.AudioManager.class);
        if (focus == null) {
            focus = new android.media.AudioFocusRequest.Builder(android.media.AudioManager.AUDIOFOCUS_GAIN_TRANSIENT)
                .setAudioAttributes(new android.media.AudioAttributes.Builder()
                    .setUsage(android.media.AudioAttributes.USAGE_GAME)
                    .setContentType(android.media.AudioAttributes.CONTENT_TYPE_MUSIC).build())
                .setOnAudioFocusChangeListener(c -> {})
                .build();
        }
        am.requestAudioFocus(focus);
    }

    @Override
    protected void onPause() {
        if (focus != null) getSystemService(android.media.AudioManager.class).abandonAudioFocusRequest(focus);
        super.onPause();
    }
}
