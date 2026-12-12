package no.gehoer;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/**
 * Påminninga: når det er tid for gjentaking, kjem eit varsel, sjølv om Gehør
 * er lukka. Alarmen vert sett av GehoerActivity.remind; denne mottakaren
 * syner varselet, og eit trykk på det opnar spelet på gjentakinga.
 */
public class Paaminning extends BroadcastReceiver {
    static final String CHANNEL = "gjentaking";

    @Override
    public void onReceive(Context c, Intent i) {
        NotificationManager nm = c.getSystemService(NotificationManager.class);
        if (nm == null) return;
        nm.createNotificationChannel(new NotificationChannel(CHANNEL, "Gjentaking", NotificationManager.IMPORTANCE_DEFAULT));
        // straight into gjentaking: the game opens, or comes forward, on it
        Intent go = new Intent(c, GehoerActivity.class)
            .putExtra(GehoerActivity.REVIEW, true)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP);
        PendingIntent open = PendingIntent.getActivity(c, 0, go,
            PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        Notification n = new Notification.Builder(c, CHANNEL)
            .setSmallIcon(c.getResources().getIdentifier("varsel", "drawable", c.getPackageName())) // the G clef, white, as a status bar icon must be (res/drawable/varsel.xml; the build makes no R class)
            .setContentTitle(i.getStringExtra("title"))
            .setContentText(i.getStringExtra("text"))
            .setContentIntent(open)
            .setAutoCancel(true)
            .build();
        nm.notify(1, n);
    }
}
